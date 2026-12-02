package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const penyimpanan = "/storage/emulated/0/"
const pemindaian = `cd /storage/emulated/0 || exit; find . -type f -print0 || printf "ZEDLABS-AKSES-TERBATAS\000"`

var seri string

func pilihSeriUSB() (string, error) {
	ctx, batal := context.WithTimeout(context.Background(), 8*time.Second)
	defer batal()
	hasil, err := exec.CommandContext(ctx, "adb", "-d", "get-serialno").Output()
	nama := strings.TrimSpace(string(hasil))
	if err != nil || !filepath.IsLocal(nama) || filepath.Base(nama) != nama || nama == "." {
		return "", errors.New("hubungkan satu ponsel Android melalui USB dan izinkan debugging, atau tetapkan ZEDLABS_ANDROID_SERI")
	}
	return nama, nil
}

func adb() (string, error) {
	ctx, batal := context.WithTimeout(context.Background(), 8*time.Second)
	defer batal()
	keluaran, err := exec.CommandContext(ctx, "adb", "devices", "-l").Output()
	if err != nil {
		return "", err
	}
	for _, baris := range strings.Split(string(keluaran), "\n") {
		kolom := strings.Fields(baris)
		if len(kolom) < 2 || kolom[0] != seri {
			continue
		}
		if kolom[1] == "device" && strings.Contains(baris, " usb:") {
			return baris, nil
		}
		if kolom[1] == "device" {
			usb, err := exec.CommandContext(ctx, "adb", "-d", "get-serialno").Output()
			if err == nil && strings.TrimSpace(string(usb)) == seri {
				return baris, nil
			}
		}
		return "", fmt.Errorf("status %s. Buka kunci ponsel dan izinkan debugging USB", kolom[1])
	}
	return "", errors.New("menunggu ponsel Android tersambung melalui USB")
}

func perintah(batas time.Duration, arg ...string) (*exec.Cmd, context.CancelFunc) {
	ctx, batal := context.WithTimeout(context.Background(), batas)
	return exec.CommandContext(ctx, "adb", append([]string{"-s", seri}, arg...)...), batal
}

func shell(naskah string) (string, error) {
	cmd, batal := perintah(2*time.Minute, "shell", "-T", naskah)
	defer batal()
	hasil, err := cmd.Output()
	return string(hasil), err
}

func kutip(teks string) string { return "'" + strings.ReplaceAll(teks, "'", "'\"'\"'") + "'" }

func jalur(nama string) (string, error) {
	if nama == "." || !filepath.IsLocal(nama) || path.Clean(nama) != nama || strings.ContainsAny(nama, "\\\x00") {
		return "", errors.New("jalur berkas tidak sah")
	}
	return penyimpanan + nama, nil
}

func hashPonsel(alamat string) (string, error) {
	hasil, err := shell("sha256sum < " + kutip(alamat))
	if err != nil {
		return "", err
	}
	kolom := strings.Fields(hasil)
	if len(kolom) == 0 || len(kolom[0]) != 64 {
		return "", errors.New("ponsel tidak mengembalikan SHA-256")
	}
	return kolom[0], nil
}

func hashLokal(akar *os.Root, nama string) (string, error) {
	berkas, err := akar.Open(nama)
	if err != nil {
		return "", err
	}
	defer berkas.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, berkas); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func daftar() ([]string, error) {
	hasil, err := shell(pemindaian)
	nama := strings.Split(strings.TrimSuffix(hasil, "\x00"), "\x00")
	if err == nil && len(nama) > 0 && nama[len(nama)-1] == "ZEDLABS-AKSES-TERBATAS" {
		fmt.Fprintln(os.Stderr, "Sebagian lokasi dibatasi Android. Pencadangan diteruskan untuk berkas yang dapat dibaca.")
		nama = nama[:len(nama)-1]
	}
	for i := range nama {
		nama[i] = strings.TrimPrefix(nama[i], "./")
	}
	return nama, err
}

func salin(akar *os.Root, nama string, simpanVersi bool) (bool, error) {
	alamat, err := jalur(nama)
	if err != nil {
		return false, err
	}
	sumber, err := hashPonsel(alamat)
	if err != nil {
		return false, err
	}
	tujuan := filepath.Join("berkas", nama)
	lama, err := hashLokal(akar, tujuan)
	if err == nil && lama == sumber {
		return false, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if lama != "" && !simpanVersi {
		return false, errors.New("konflik: isi berkas di komputer berbeda")
	}
	if err := os.MkdirAll(filepath.Join(akar.Name(), filepath.Dir(tujuan)), 0700); err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Join(akar.Name(), "sementara"), 0700); err != nil {
		return false, err
	}
	sementara := filepath.Join("sementara", fmt.Sprintf("%x", sha256.Sum256([]byte(nama))))
	berkas, err := akar.OpenFile(sementara, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return false, err
	}
	cmd, batal := perintah(2*time.Hour, "exec-out", "cat "+kutip(alamat))
	defer batal()
	hash := sha256.New()
	var ukuran int64
	if tahapBerjalan.Aktif {
		if hasil, err := shell("stat -c %s -- " + kutip(alamat)); err == nil {
			ukuran, _ = strconv.ParseInt(strings.TrimSpace(hasil), 10, 64)
		}
	}
	cmd.Stdout = io.MultiWriter(berkas, hash, hitungTransfer(ukuran))
	err = cmd.Run()
	if err == nil {
		err = berkas.Sync()
	}
	tutup := berkas.Close()
	if err != nil {
		return false, err
	}
	if tutup != nil {
		return false, tutup
	}
	if fmt.Sprintf("%x", hash.Sum(nil)) != sumber {
		return false, errors.New("isi berubah atau transfer terputus")
	}
	if waktu, err := shell("stat -c %Y -- " + kutip(alamat)); err == nil {
		if detik, err := strconv.ParseInt(strings.TrimSpace(waktu), 10, 64); err == nil {
			tanggal := time.Unix(detik, 0)
			if err := os.Chtimes(filepath.Join(akar.Name(), sementara), tanggal, tanggal); err != nil {
				return false, err
			}
		}
	}
	if lama != "" {
		versi := filepath.Join("versi", lama, nama)
		if err := os.MkdirAll(filepath.Join(akar.Name(), filepath.Dir(versi)), 0700); err != nil {
			return false, err
		}
		if err := os.Link(filepath.Join(akar.Name(), tujuan), filepath.Join(akar.Name(), versi)); err != nil && !os.IsExist(err) {
			return false, err
		}
	}
	return true, os.Rename(filepath.Join(akar.Name(), sementara), filepath.Join(akar.Name(), tujuan))
}

func cadangkan(akar *os.Root) error {
	laporTahap("Memindai penyimpanan ponsel", 0, 0)
	nama, err := daftar()
	if err != nil {
		return err
	}
	nama = slices.DeleteFunc(nama, func(berkas string) bool { return berkas == "" })
	baru, gagal := 0, 0
	for i, berkas := range nama {
		laporTahap("Memeriksa dan menyalin cadangan", i, len(nama))
		berubah, err := salin(akar, berkas, true)
		if err != nil {
			gagal++
			fmt.Fprintf(os.Stderr, "Gagal mencadangkan %q (%v)\n", berkas, err)
			if _, err := adb(); err != nil {
				return err
			}
			if errors.Is(err, syscall.ENOSPC) {
				break
			}
		} else if berubah {
			baru++
		}
	}
	fmt.Printf("%s · %d berkas disalin, %d gagal\n", time.Now().Format(time.DateTime), baru, gagal)
	if gagal > 0 {
		return errors.New("pencadangan sebagian gagal dan akan dicoba ulang")
	}
	return nil
}

func setuju(pesan, nama string) bool {
	fmt.Printf("%s %q? Ketik YA untuk menyetujui: ", pesan, nama)
	jawaban, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(jawaban) == "YA"
}

func bersihkan(akar *os.Root, nama string) error {
	alamat, err := jalur(nama)
	if err != nil {
		return err
	}
	if !kandidat(nama) {
		return errors.New("berkas tidak termasuk kandidat pembersihan")
	}
	laporTahap("Memeriksa salinan sebelum penghapusan", 0, 1)
	hash, err := hashLokal(akar, filepath.Join("berkas", nama))
	if err != nil {
		return fmt.Errorf("cadangan terverifikasi diperlukan: %w", err)
	}
	fmt.Printf("Kandidat terverifikasi: %q\nKONFIRMASI PEMINDAHAN\n", nama)
	if !setuju("Hapus berkas dari ponsel", nama) {
		return nil
	}
	laporTahap("Memverifikasi dan menghapus sumber", 0, 1)
	_, err = shell("h=$(sha256sum < " + kutip(alamat) + ") && [ \"${h%% *}\" = " + kutip(hash) + " ] && rm -- " + kutip(alamat))
	if err != nil {
		return errors.New("penghapusan gagal atau isi berkas berbeda dari cadangan")
	}
	return nil
}

func pulihkan(akar *os.Root, nama string) error {
	alamat, err := jalur(nama)
	if err != nil {
		return err
	}
	berkas := filepath.Join("berkas", nama)
	hash, err := hashLokal(akar, berkas)
	if err != nil {
		return err
	}
	ada, err := shell("if [ -e " + kutip(alamat) + " ] || [ -L " + kutip(alamat) + " ]; then printf ada; fi")
	if err != nil {
		return err
	}
	if ada == "ada" {
		hasil, err := hashPonsel(alamat)
		if err != nil {
			return err
		}
		if hasil == hash {
			fmt.Printf("Dilewati, isi sudah sama: %q\n", nama)
			return nil
		}
		return fmt.Errorf("konflik: isi berkas di ponsel berbeda pada %q", nama)
	}
	sumber, err := akar.Open(berkas)
	if err != nil {
		return err
	}
	defer sumber.Close()
	info, err := sumber.Stat()
	if err != nil {
		return err
	}
	sementara, err := shell("mkdir -p " + kutip(path.Dir(alamat)) + " && mktemp " + kutip(path.Dir(alamat)+"/.zedlabs-pulih.XXXXXXXX"))
	if err != nil {
		return err
	}
	sementara = strings.TrimSpace(sementara)
	if !strings.HasPrefix(sementara, path.Dir(alamat)+"/.zedlabs-pulih.") || path.Dir(sementara) != path.Dir(alamat) {
		return errors.New("jalur sementara ponsel tidak sah")
	}
	defer shell("rm -f -- " + kutip(sementara))
	cmd, batal := perintah(2*time.Hour, "shell", "-T", "cat > "+kutip(sementara))
	defer batal()
	cmd.Stdin = io.TeeReader(sumber, hitungTransfer(info.Size()))
	if err := cmd.Run(); err != nil {
		return err
	}
	hasil, err := hashPonsel(sementara)
	if err != nil || hasil != hash {
		return errors.New("verifikasi berkas pemulihan gagal")
	}
	tanggal := info.ModTime().UTC().Format("200601021504.05")
	if _, err := shell("TZ=UTC touch -m -t " + kutip(tanggal) + " -- " + kutip(sementara)); err != nil {
		return err
	}
	_, err = shell("mv -nT -- " + kutip(sementara) + " " + kutip(alamat) + " && [ ! -e " + kutip(sementara) + " ]")
	return err
}

func jalankan() error {
	if len(os.Args) < 2 {
		return errors.New("Gunakan: panel, status, pantau, cadangkan, layar, layar-virtual <aplikasi>, rapikan, kandidat, hapus-kandidat, salin, pindahkan, kirim, bersihkan, atau pulihkan")
	}
	seri = os.Getenv("ZEDLABS_ANDROID_SERI")
	if seri != "" && (!filepath.IsLocal(seri) || filepath.Base(seri) != seri) {
		return errors.New("nomor seri tidak sah")
	}
	rumah, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dasar := filepath.Join(rumah, "Cadangan Android")
	folderStatus := filepath.Join(dasar, seri)
	aksi := os.Args[1]
	if aksi == "panel" {
		return panel(folderStatus)
	}
	if seri == "" {
		for {
			seri, err = pilihSeriUSB()
			if err == nil {
				break
			}
			if aksi == "rapikan" {
				entri, bacaErr := os.ReadDir(dasar)
				if bacaErr == nil {
					folder := slices.DeleteFunc(entri, func(e os.DirEntry) bool { return !e.IsDir() })
					if len(folder) == 1 {
						return rapikan(filepath.Join(dasar, folder[0].Name()))
					}
				}
			}
			if aksi != "pantau" {
				return err
			}
			fmt.Fprintln(os.Stderr, err)
			time.Sleep(5 * time.Second)
		}
	}
	folder := filepath.Join(dasar, seri)
	if aksi == "rapikan" {
		return rapikan(folder)
	}
	if aksi != "pantau" {
		laporTahap("Memeriksa sambungan USB", 0, 0)
		hasil, err := adb()
		if err != nil {
			return err
		}
		if aksi == "status" {
			laporTahap("Membaca ruang penyimpanan ponsel", 0, 0)
			fmt.Println(hasil)
			ruang, err := shell("df -h /storage/emulated/0")
			fmt.Print(ruang)
			return err
		}
	}
	if aksi == "layar" || aksi == "layar-virtual" {
		program, err := exec.LookPath(filepath.Join(rumah, ".local", "opt", "zedlabs-android", "scrcpy", "scrcpy"))
		if err != nil {
			program, err = exec.LookPath("scrcpy")
		}
		if err != nil {
			program, err = exec.LookPath(filepath.Join(rumah, ".local", "bin", "scrcpy"))
		}
		if err != nil {
			return errors.New("pasang scrcpy agar layar ponsel dapat ditampilkan")
		}
		arg := []string{"--serial", seri, "--turn-screen-off"}
		if aksi == "layar-virtual" {
			if len(os.Args) != 3 || strings.HasPrefix(os.Args[2], "+") || strings.TrimSpace(os.Args[2]) == "" {
				return errors.New("masukkan nama aplikasi atau nama paket Android")
			}
			paket := os.Args[2]
			if !strings.Contains(paket, ".") {
				paket = "?" + paket
			}
			arg = []string{"--serial", seri, "--new-display", "--no-audio", "--start-app=" + paket}
		}
		cmd := exec.Command(program, arg...)
		adbProgram, err := exec.LookPath("adb")
		if err != nil {
			return err
		}
		cmd.Env = append(os.Environ(), "ADB="+adbProgram, "SDL_APP_ID=id.zedlabs.Android")
		if server := filepath.Join(filepath.Dir(program), "scrcpy-server"); filepath.IsAbs(program) {
			if _, err := os.Stat(server); err == nil {
				cmd.Env = append(cmd.Env, "SCRCPY_SERVER_PATH="+server)
			}
		}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		return cmd.Run()
	}
	if aksi == "kandidat" {
		laporTahap("Memindai kandidat pembersihan", 0, 0)
		nama, err := daftar()
		if err != nil {
			return err
		}
		for i, berkas := range nama {
			laporTahap("Memeriksa kandidat pembersihan", i, len(nama))
			if kandidat(berkas) {
				alamat, err := jalur(berkas)
				if err != nil {
					return err
				}
				ukuran, err := shell("stat -c %s -- " + kutip(alamat))
				if err != nil {
					return err
				}
				fmt.Printf("%q · %s byte\n", berkas, strings.TrimSpace(ukuran))
			}
		}
		return nil
	}
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	akar, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer akar.Close()
	if aksi == "hapus-kandidat" {
		return bersihkanMassal(akar)
	}
	kunci, err := akar.OpenFile(".kunci", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer kunci.Close()
	if aksi == "pantau" {
		kunciPantau, err := akar.OpenFile(".kunci-pantau", os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			return err
		}
		defer kunciPantau.Close()
		if err := ambilKunci(kunciPantau); err != nil {
			return nil
		}
		defer lepasKunci(kunciPantau)
		jalankanPelaporPantau(folderStatus)
		var koneksi, pesan string
		var jadwal time.Time
		for {
			hasil, err := adb()
			if err != nil {
				koneksi = ""
				laporKemajuan(kemajuan{Tahap: err.Error()})
				if pesan != err.Error() {
					fmt.Println(err)
					pesan = err.Error()
				}
			} else {
				pesan = ""
				if hasil != koneksi {
					koneksi = hasil
					jadwal = time.Time{}
				}
				if time.Now().After(jadwal) {
					if ambilKunci(kunci) != nil {
						laporKemajuan(kemajuan{Tahap: "Menunggu operasi berkas lain selesai"})
						time.Sleep(3 * time.Second)
						continue
					}
					fmt.Println("Memeriksa dan mencadangkan berkas ponsel.")
					err := cadangkan(akar)
					lepasKunci(kunci)
					jadwal = time.Now().Add(15 * time.Minute)
					if err != nil {
						fmt.Fprintln(os.Stderr, err)
						jadwal = time.Now().Add(30 * time.Second)
						laporKemajuan(kemajuan{Tahap: "Pencadangan terhenti · mencoba kembali"})
					} else {
						laporKemajuan(kemajuan{Tahap: "Pencadangan selesai · menunggu pemeriksaan berikutnya"})
					}
				}
			}
			time.Sleep(3 * time.Second)
		}
	}
	if err := ambilKunci(kunci); err != nil {
		return errors.New("pencadangan sedang berlangsung, coba lagi setelah selesai")
	}
	switch aksi {
	case "cadangkan":
		return cadangkan(akar)
	case "salin", "pindahkan", "kirim":
		if len(os.Args) != 3 {
			return errors.New("masukkan jalur relatif berkas atau folder")
		}
		return transfer(akar, aksi, os.Args[2])
	case "bersihkan", "pulihkan":
		if len(os.Args) != 3 {
			return errors.New("masukkan satu jalur berkas relatif")
		}
		if aksi == "bersihkan" {
			return bersihkan(akar, os.Args[2])
		}
		return pulihkan(akar, os.Args[2])
	}
	return errors.New("perintah tidak dikenal")
}

func main() {
	aktifkanKemajuanPanel()
	if aplikasi, err := os.Executable(); err == nil {
		for _, alat := range []string{
			filepath.Join(filepath.Dir(aplikasi), "scrcpy"),
			filepath.Join(os.Getenv("HOME"), ".local", "opt", "zedlabs-android", "scrcpy"),
		} {
			// ADB yang disertakan dipilih sebelum ADB sistem.
			os.Setenv("PATH", alat+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
	}
	if err := jalankan(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
