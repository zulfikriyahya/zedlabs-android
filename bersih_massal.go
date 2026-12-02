package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
)

func kandidat(nama string) bool {
	bagian := strings.Split(path.Dir(nama), "/")
	if len(bagian) >= 4 && bagian[0] == "Android" && bagian[1] == "data" && bagian[3] == "cache" {
		return true
	}
	for _, folder := range bagian {
		switch folder {
		case ".thumbnails", ".Trash", ".trash":
			return true
		}
	}
	return false
}

func bersihkanMassal(akar *os.Root) error {
	kunci, err := akar.OpenFile(".kunci-bersih", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer kunci.Close()
	if err := ambilKunci(kunci); err != nil {
		return errors.New("pembersihan sedang berjalan")
	}
	defer lepasKunci(kunci)

	laporTahap("Memindai cache, thumbnail, dan sampah", 0, 0)
	nama, err := daftar()
	if err != nil {
		return err
	}
	var alamat []string
	for _, berkas := range nama {
		if kandidat(berkas) {
			sumber, err := jalur(berkas)
			if err != nil {
				return err
			}
			alamat = append(alamat, sumber)
		}
	}
	berhasil, gagal, dilewati := 0, 0, 0
	defer func() {
		fmt.Printf("Pembersihan: %d dihapus, %d gagal, %d dilewati dari %d berkas.\n", berhasil, gagal, dilewati, len(alamat))
	}()
	for i := 0; i < len(alamat); {
		laporTahap("Menghapus kandidat dari ponsel", i, len(alamat))
		var naskah strings.Builder
		naskah.WriteString("for f in ")
		j := i
		for j < len(alamat) && naskah.Len() < 14000 {
			naskah.WriteString(kutip(alamat[j]))
			naskah.WriteByte(' ')
			j++
		}
		naskah.WriteString(`; do if [ -f "$f" ] && [ ! -L "$f" ]; then if rm -- "$f" 2>/dev/null; then printf H; else printf G; fi; else printf L; fi; done`)
		hasil, err := shell(naskah.String())
		for _, kode := range hasil {
			switch kode {
			case 'H':
				berhasil++
			case 'G':
				gagal++
			case 'L':
				dilewati++
			}
		}
		if err != nil || len(hasil) != j-i {
			return errors.New("pembersihan terhenti karena respons ADB tidak lengkap")
		}
		i = j
	}
	if gagal > 0 {
		return errors.New("sebagian berkas gagal dihapus karena akses dibatasi atau berkas sedang berubah")
	}
	return nil
}
