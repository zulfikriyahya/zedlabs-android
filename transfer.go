package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func transfer(akar *os.Root, aksi, nama string) error {
	alamat, err := jalur(nama)
	if err != nil {
		return err
	}
	laporTahap("Menyusun daftar berkas untuk transfer", 0, 0)
	var daftarBerkas []string
	if aksi == "kirim" {
		dasar, err := akar.OpenRoot("berkas")
		if err != nil {
			return err
		}
		defer dasar.Close()
		err = fs.WalkDir(dasar.FS(), nama, func(jalur string, item fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if item.Type().IsRegular() {
				daftarBerkas = append(daftarBerkas, jalur)
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		hasil, err := shell("cd " + kutip(penyimpanan) + " && find " + kutip("./"+nama) + " -type f -print0")
		if err != nil {
			return fmt.Errorf("gagal membaca %q: %w", alamat, err)
		}
		for _, berkas := range strings.Split(strings.TrimSuffix(hasil, "\x00"), "\x00") {
			if berkas != "" {
				daftarBerkas = append(daftarBerkas, strings.TrimPrefix(berkas, "./"))
			}
		}
	}
	if len(daftarBerkas) == 0 {
		return errors.New("tidak ada berkas yang dapat ditransfer")
	}
	type terverifikasi struct{ nama, hash string }
	var siap []terverifikasi
	var gagal []error
	tahap := "Menyalin dan memverifikasi berkas"
	if aksi == "kirim" {
		tahap = "Mengirim dan memverifikasi berkas"
	}
	for i, berkas := range daftarBerkas {
		laporTahap(tahap, i, len(daftarBerkas))
		if aksi == "kirim" {
			if err := pulihkan(akar, berkas); err != nil {
				gagal = append(gagal, fmt.Errorf("%q: %w", berkas, err))
			}
			continue
		}
		berubah, err := salin(akar, berkas, false)
		if err != nil {
			gagal = append(gagal, fmt.Errorf("%q: %w", berkas, err))
			continue
		}
		if !berubah {
			fmt.Printf("Dilewati, isi sudah sama: %q\n", berkas)
		}
		if aksi == "pindahkan" {
			hash, err := hashLokal(akar, filepath.Join("berkas", berkas))
			if err != nil {
				gagal = append(gagal, err)
				continue
			}
			siap = append(siap, terverifikasi{berkas, hash})
		}
	}
	if len(gagal) > 0 {
		return errors.Join(gagal...)
	}
	if aksi != "pindahkan" {
		fmt.Printf("Selesai memeriksa %d berkas.\n", len(daftarBerkas))
		return nil
	}
	var daftarHapus strings.Builder
	for _, berkas := range siap {
		fmt.Fprintf(&daftarHapus, "%q\n", berkas.nama)
	}
	fmt.Print(daftarHapus.String())
	fmt.Println("KONFIRMASI PEMINDAHAN")
	if !setuju("Hapus sumber yang terverifikasi di atas", nama) {
		return nil
	}

	for i, berkas := range siap {
		laporTahap("Memverifikasi dan menghapus sumber", i, len(siap))
		alamat, err := jalur(berkas.nama)
		if err == nil {
			_, err = shell("h=$(sha256sum < " + kutip(alamat) + ") && [ \"${h%% *}\" = " + kutip(berkas.hash) + " ] && rm -- " + kutip(alamat))
		}
		if err != nil {
			return fmt.Errorf("pemindahan berhenti pada %q: %w", berkas.nama, err)
		}
	}
	fmt.Printf("%d berkas berhasil dipindahkan.\n", len(siap))
	return nil
}
