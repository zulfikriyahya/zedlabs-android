package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var (
	latar      = color.NRGBA{R: 244, G: 240, B: 229, A: 255}
	permukaan  = color.NRGBA{R: 255, G: 253, B: 245, A: 255}
	sekunder   = color.NRGBA{R: 209, G: 194, B: 255, A: 255}
	teksUtama  = color.NRGBA{R: 25, G: 26, B: 32, A: 255}
	teksRedup  = color.NRGBA{R: 77, G: 76, B: 86, A: 255}
	aksen      = color.NRGBA{R: 255, G: 215, B: 89, A: 255}
	hijau      = color.NRGBA{R: 169, G: 237, B: 205, A: 255}
	peringatan = color.NRGBA{R: 255, G: 176, B: 160, A: 255}
)

type tindakanPanel struct {
	kode, label string
	ikon        widget.Image
	klik        widget.Clickable
}

type kabarPanel struct {
	hasil     string
	jawab     chan bool
	selesai   bool
	layar     bool
	layarSiap bool
	kemajuan  *kemajuan
}

func panel(folder string) error {
	aplikasi, err := os.Executable()
	if err != nil {
		return err
	}
	go func() {
		jendela := new(app.Window)
		jendela.Option(app.Title("ZEDLABS Android"), app.Size(1120, 760), app.MinSize(650, 540))
		if err := tampilkanPanel(jendela, aplikasi, folder); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
	return nil
}

func tampilkanPanel(jendela *app.Window, aplikasi, folder string) error {
	tema, err := temaPanel()
	if err != nil {
		return err
	}
	kelompok := []struct {
		judul    string
		tindakan []tindakanPanel
	}{
		{"Perangkat", []tindakanPanel{
			{kode: "status", label: "Periksa USB", ikon: ikonPanel("aksi-status")},
			{kode: "cadangkan", label: "Cadangkan", ikon: ikonPanel("aksi-cadangkan")},
			{kode: "rapikan", label: "Lihat cadangan", ikon: ikonPanel("aksi-rapikan")},
		}},
		{"Transfer berkas", []tindakanPanel{
			{kode: "salin", label: "Salin", ikon: ikonPanel("aksi-salin")},
			{kode: "pindahkan", label: "Pindahkan", ikon: ikonPanel("aksi-pindahkan")},
			{kode: "kirim", label: "Kirim kembali", ikon: ikonPanel("aksi-kirim")},
		}},
		{"Perawatan", []tindakanPanel{
			{kode: "kandidat", label: "Lihat kandidat", ikon: ikonPanel("aksi-kandidat")},
			{kode: "hapus-kandidat", label: "Hapus kandidat", ikon: ikonPanel("aksi-bersihkan")},
		}},
		{"Layar Android", []tindakanPanel{
			{kode: "layar", label: "Tampilkan layar ponsel", ikon: ikonPanel("aksi-layar")},
			{kode: "layar-virtual", label: "Buka layar virtual", ikon: ikonPanel("aksi-layar-virtual")},
		}},
	}
	merek := ikonPanel("zedlabs-android")
	var jalur, namaApp, keluaran widget.Editor
	jalur.SingleLine, namaApp.SingleLine = true, true
	keluaran.ReadOnly = true
	keluaran.SetText("Hubungkan ponsel melalui kabel USB, lalu setujui debugging jika diminta.")
	daftar := widget.List{List: layout.List{Axis: layout.Vertical}}
	var setujui, batal widget.Clickable
	var ops op.Ops
	kabar := make(chan kabarPanel, 16)
	var jawab chan bool
	sibuk := false
	status := "Siap"
	var pembaruan time.Time
	var otomatis, manual kemajuan
	var layarMenunggu, layarAktif int
	kirimKabar := func(hasil kabarPanel) {
		kabar <- hasil
		jendela.Invalidate()
	}
	for {
		switch peristiwa := jendela.Event().(type) {
		case app.ViewEvent:
			aturIkonJendela(peristiwa)
		case app.DestroyEvent:
			if jawab != nil {
				jawab <- false
			}
			return peristiwa.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, peristiwa)
			if !gtx.Now.Before(pembaruan) {
				otomatis = bacaStatusPantau(folder, gtx.Now)
				pembaruan = gtx.Now.Add(time.Second)
			}
			gtx.Execute(op.InvalidateCmd{At: pembaruan})
			for len(kabar) != 0 {
				baru := <-kabar
				if baru.layar {
					switch {
					case baru.layarSiap && !baru.selesai:
						layarMenunggu--
						layarAktif++
					case baru.layarSiap:
						layarAktif--
					default:
						layarMenunggu--
					}
					if baru.hasil != "" && !sibuk {
						keluaran.SetText(baru.hasil)
					}
					continue
				}
				if baru.kemajuan != nil {
					manual = *baru.kemajuan
					continue
				}
				keluaran.SetText(baru.hasil)
				jawab = baru.jawab
				sibuk = !baru.selesai
				switch {
				case jawab != nil:
					status = "Menunggu persetujuan"
					manual = kemajuan{Tahap: "Tinjau daftar berkas sebelum menghapus sumber"}
					daftar.Position.First = len(kelompok) + 2
					if gtx.Constraints.Max.X >= gtx.Dp(1050) {
						daftar.Position.First = len(kelompok)/2 + 2
					}
					daftar.Position.Offset = 0
				case sibuk:
					status = "Sedang berjalan"
				default:
					manual = kemajuan{}
					status = "Siap"
				}
			}
			if ya, tidak := setujui.Clicked(gtx), batal.Clicked(gtx); jawab != nil && (ya || tidak) {
				jawab <- ya && !tidak
				jawab = nil
				status = "Sedang berjalan"
				manual = kemajuan{Tahap: "Memproses keputusan", Aktif: true}
			}
			for i := range kelompok {
				for j := range kelompok[i].tindakan {
					tindakan := &kelompok[i].tindakan[j]
					for tindakan.klik.Clicked(gtx) {
						layar := tindakan.kode == "layar" || tindakan.kode == "layar-virtual"
						if jawab != nil || (sibuk && !layar) {
							continue
						}
						arg := []string{tindakan.kode}
						switch tindakan.kode {
						case "salin", "pindahkan", "kirim", "bersihkan":
							arg = append(arg, strings.TrimSpace(jalur.Text()))
						case "layar-virtual":
							arg = append(arg, strings.TrimSpace(namaApp.Text()))
						}
						if len(arg) == 2 && arg[1] == "" {
							keluaran.SetText("Isi jalur berkas, folder, atau nama aplikasi untuk tindakan ini.")
							continue
						}
						if layar {
							layarMenunggu++
						} else {
							sibuk = true
							status = "Sedang berjalan"
							manual = kemajuan{Tahap: tindakan.label + " sedang dijalankan", Aktif: true}
						}
						if !sibuk || !layar {
							keluaran.SetText(tindakan.label + " sedang dijalankan.")
						}
						go jalankanPanel(aplikasi, arg, layar, kirimKabar)
					}
				}
			}
			statusJudul := status
			if !sibuk {
				switch {
				case otomatis.Aktif:
					statusJudul = "Cadangan berjalan"
				case layarMenunggu > 0:
					statusJudul = "Membuka mirroring"
				}
			}
			paint.Fill(gtx.Ops, latar)
			baris := []layout.Widget{
				func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return kartuPanel(gtx, aksen, 17, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(64), gtx.Dp(64)))
								return merek.Layout(gtx)
							}),
							layout.Rigid(layout.Spacer{Width: 16}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(judulPanel(tema, 34, "ZEDLABS Android")),
									layout.Rigid(labelPanel(tema, 14, "Cadangan, transfer, dan layar melalui USB", teksUtama)))
							}),
							layout.Rigid(layout.Spacer{Width: 10}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return bingkaiPanel(gtx, permukaan, 8, 2, 0, judulPanel(tema, 13, statusJudul))
							}),
						)
					})
				},
				func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return kartuPanel(gtx, permukaan, 12, func(gtx layout.Context) layout.Dimensions {
						isi := []layout.FlexChild{layout.Rigid(barisKemajuan(tema, "Cadangan otomatis", otomatis))}
						if manual.Tahap != "" {
							isi = append(isi, layout.Rigid(layout.Spacer{Height: 8}.Layout), layout.Rigid(barisKemajuan(tema, "Operasi manual", manual)))
						}
						if layarMenunggu > 0 || layarAktif > 0 {
							info := kemajuan{Tahap: fmt.Sprintf("%d layar aktif", layarAktif)}
							if layarMenunggu > 0 {
								info.Tahap = fmt.Sprintf("Membuka %d layar", layarMenunggu)
								if layarAktif > 0 {
									info.Tahap += fmt.Sprintf(" · %d aktif", layarAktif)
								}
								info.Aktif = true
							}
							isi = append(isi, layout.Rigid(layout.Spacer{Height: 8}.Layout), layout.Rigid(barisKemajuan(tema, "Mirroring", info)))
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, isi...)
					})
				},
			}
			lebar := gtx.Constraints.Max.X >= gtx.Dp(1050)
			var kartu []layout.Widget
			for i, grup := range kelompok {
				kartu = append(kartu, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					if lebar {
						gtx.Constraints.Min.Y = min(gtx.Dp(172), gtx.Constraints.Max.Y)
					}
					return kartuPanel(gtx, permukaan, 16, func(gtx layout.Context) layout.Dimensions {
						isi := []layout.FlexChild{layout.Rigid(judulPanel(tema, 21, grup.judul)), layout.Rigid(layout.Spacer{Height: 10}.Layout)}
						switch grup.judul {
						case "Transfer berkas":
							isi = append(isi, layout.Rigid(editorPanel(tema, &jalur, "Jalur Android, misalnya DCIM/Camera")), layout.Rigid(layout.Spacer{Height: 10}.Layout))
						case "Layar Android":
							isi = append(isi, layout.Rigid(editorPanel(tema, &namaApp, "Nama aplikasi untuk layar virtual")), layout.Rigid(layout.Spacer{Height: 10}.Layout))
						}
						var tombol []layout.FlexChild
						for j := range kelompok[i].tindakan {
							tindakan := &kelompok[i].tindakan[j]
							if j != 0 {
								tombol = append(tombol, layout.Rigid(layout.Spacer{Width: 8}.Layout))
							}
							tombol = append(tombol, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								utama := tindakan.kode == "cadangkan" || tindakan.kode == "layar"
								if sibuk && tindakan.kode != "layar" && tindakan.kode != "layar-virtual" {
									gtx = gtx.Disabled()
								}
								return tombolPanel(gtx, tema, tindakan, utama)
							}))
						}
						isi = append(isi, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, tombol...)
						}))
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, isi...)
					})
				})
			}
			if lebar {
				for i := 0; i < len(kartu); i += 2 {
					kiri, kanan := kartu[i], kartu[i+1]
					baris = append(baris, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{}.Layout(gtx, layout.Flexed(1, kiri),
							layout.Rigid(layout.Spacer{Width: 12}.Layout), layout.Flexed(1, kanan))
					})
				}
			} else {
				baris = append(baris, kartu...)
			}
			baris = append(baris, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return kartuPanel(gtx, permukaan, 16, func(gtx layout.Context) layout.Dimensions {
					isi := []layout.FlexChild{
						layout.Rigid(judulPanel(tema, 21, "Hasil")),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Max.Y = gtx.Dp(155)
							gtx.Constraints.Min.Y = gtx.Dp(75)
							return material.Editor(tema, &keluaran, "").Layout(gtx)
						}),
					}
					if jawab != nil {
						isi = append(isi, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gaya := material.Button(tema, &setujui, "Ya, hapus dari ponsel")
									gaya.Background, gaya.Color = peringatan, teksUtama
									gaya.CornerRadius = 0
									return bingkaiPanel(gtx, peringatan, 2, 2, 2, gaya.Layout)
								}),
								layout.Rigid(layout.Spacer{Width: 8}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gaya := material.Button(tema, &batal, "Batal")
									gaya.Background, gaya.Color = permukaan, teksUtama
									gaya.CornerRadius = 0
									return bingkaiPanel(gtx, permukaan, 2, 2, 2, gaya.Layout)
								}))
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, isi...)
				})
			})
			layout.UniformInset(23).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return material.List(tema, &daftar).Layout(gtx, len(baris), func(gtx layout.Context, i int) layout.Dimensions {
					return layout.Inset{Bottom: 12, Right: 10}.Layout(gtx, baris[i])
				})
			})
			peristiwa.Frame(gtx.Ops)
		}
	}
}

func kartuPanel(gtx layout.Context, warna color.NRGBA, jarak unit.Dp, isi layout.Widget) layout.Dimensions {
	return bingkaiPanel(gtx, warna, jarak, 2, 5, isi)
}

func bingkaiPanel(gtx layout.Context, warna color.NRGBA, jarak, garis, bayangan unit.Dp, isi layout.Widget) layout.Dimensions {
	minimum := gtx.Constraints.Min
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			ukuran := gtx.Constraints.Min
			offset := gtx.Dp(bayangan)
			tutup := gtx.Dp(garis)
			muka := ukuran.Sub(image.Pt(offset, offset))
			paint.FillShape(gtx.Ops, teksUtama, clip.Rect{Min: image.Pt(offset, offset), Max: ukuran}.Op())
			paint.FillShape(gtx.Ops, teksUtama, clip.Rect{Max: muka}.Op())
			if muka.X > 2*tutup && muka.Y > 2*tutup {
				paint.FillShape(gtx.Ops, warna, clip.Rect{Min: image.Pt(tutup, tutup), Max: muka.Sub(image.Pt(tutup, tutup))}.Op())
			}
			return layout.Dimensions{Size: ukuran}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			inset := jarak + garis
			ukuran := (layout.Inset{Top: inset, Left: inset, Right: inset + bayangan, Bottom: inset + bayangan}).Layout(gtx, isi)
			ukuran.Size.X = max(ukuran.Size.X, minimum.X)
			ukuran.Size.Y = max(ukuran.Size.Y, minimum.Y)
			return ukuran
		}))
}

func labelPanel(tema *material.Theme, ukuran unit.Sp, isi string, warna color.NRGBA) layout.Widget {
	label := material.Label(tema, ukuran, isi)
	label.Color = warna
	return label.Layout
}

func judulPanel(tema *material.Theme, ukuran unit.Sp, isi string) layout.Widget {
	label := material.Label(tema, ukuran, isi)
	label.Font.Weight = font.Bold
	return label.Layout
}

func editorPanel(tema *material.Theme, editor *widget.Editor, petunjuk string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return bingkaiPanel(gtx, latar, 9, 2, 0, func(gtx layout.Context) layout.Dimensions {
			gaya := material.Editor(tema, editor, petunjuk)
			gaya.HintColor = teksRedup
			return gaya.Layout(gtx)
		})
	}
}

func tombolPanel(gtx layout.Context, tema *material.Theme, tindakan *tindakanPanel, utama bool) layout.Dimensions {
	gaya := material.ButtonLayout(tema, &tindakan.klik)
	warna := permukaan
	switch {
	case utama:
		warna = hijau
	case tindakan.kode == "hapus-kandidat":
		warna = peringatan
	case tindakan.kode == "layar-virtual":
		warna = sekunder
	}
	gaya.Background = color.NRGBA{}
	gaya.CornerRadius = 0
	return bingkaiPanel(gtx, warna, 0, 2, 2, func(gtx layout.Context) layout.Dimensions {
		return gaya.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 9, Bottom: 9, Left: 9, Right: 9}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				label := material.Label(tema, 13, tindakan.label)
				label.Font.Weight = font.SemiBold
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(20), gtx.Dp(20)))
						return tindakan.ikon.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: 7}.Layout),
					layout.Rigid(label.Layout))
			})
		})
	})
}

func barisKemajuan(tema *material.Theme, judul string, info kemajuan) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var isi []layout.FlexChild
				if info.Aktif {
					isi = append(isi, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(18), gtx.Dp(18)))
						loader := material.Loader(tema)
						loader.Color = teksUtama
						return loader.Layout(gtx)
					}), layout.Rigid(layout.Spacer{Width: 9}.Layout))
				}
				isi = append(isi, layout.Rigid(judulPanel(tema, 14, judul)), layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Flexed(1, labelPanel(tema, 14, info.ringkas(), teksRedup)))
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, isi...)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if info.Total <= 0 || !info.Aktif {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					bilah := material.ProgressBar(tema, info.fraksi())
					bilah.Height, bilah.Radius, bilah.Color = 6, 0, teksUtama
					bilah.TrackColor = sekunder
					return bilah.Layout(gtx)
				})
			}))
	}
}

func jalankanPanel(aplikasi string, arg []string, layar bool, tampil func(kabarPanel)) {
	cmd := exec.Command(aplikasi, arg...)
	cmd.Env = append(os.Environ(), "ZEDLABS_KEMAJUAN=1")
	hasil := kabarPanel{selesai: true, layar: layar}
	keluar, err := cmd.StdoutPipe()
	if err != nil {
		hasil.hasil = err.Error()
		tampil(hasil)
		return
	}
	cmd.Stderr = cmd.Stdout
	masuk, err := cmd.StdinPipe()
	if err != nil {
		hasil.hasil = err.Error()
		tampil(hasil)
		return
	}
	defer masuk.Close()
	if err := cmd.Start(); err != nil {
		hasil.hasil = err.Error()
		tampil(hasil)
		return
	}
	var log strings.Builder
	baca := bufio.NewReader(keluar)
	bolehKonfirmasi := arg[0] == "pindahkan" || arg[0] == "bersihkan"
	for {
		baris, err := baca.ReadString('\n')
		isi := strings.TrimRight(baris, "\r\n")
		switch {
		case strings.HasPrefix(isi, penandaKemajuan):
			if !layar {
				var info kemajuan
				if json.Unmarshal([]byte(strings.TrimPrefix(isi, penandaKemajuan)), &info) == nil {
					tampil(kabarPanel{kemajuan: &info})
				}
			}
		case bolehKonfirmasi && isi == "KONFIRMASI PEMINDAHAN":
			jawab := make(chan bool, 1)
			tampil(kabarPanel{hasil: log.String(), jawab: jawab})
			if <-jawab {
				fmt.Fprintln(masuk, "YA")
			}
			masuk.Close()
		default:
			log.WriteString(baris)
			if layar && !hasil.layarSiap && strings.Contains(isi, "INFO: Texture") {
				hasil.layarSiap = true
				tampil(kabarPanel{layar: true, layarSiap: true, hasil: "Mirroring aktif."})
			}
		}
		if err != nil {
			if err != io.EOF {
				fmt.Fprintln(&log, err)
			}
			break
		}
	}
	err = cmd.Wait()
	hasil.hasil = hasilPanel([]byte(log.String()), err)
	if layar && hasil.layarSiap && err == nil {
		hasil.hasil = "Mirroring ditutup."
	}
	tampil(hasil)
}

func hasilPanel(hasil []byte, err error) string {
	teks := strings.TrimSpace(string(hasil))
	if err != nil && teks == "" {
		return err.Error()
	}
	if teks == "" {
		return "Selesai."
	}
	return teks
}
