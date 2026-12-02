package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type entri struct {
	nama, jenis, bulan, hash string
}

func rapikan(folder string) error {
	laporTahap("Memindai dan mengelompokkan cadangan", 0, 0)
	dasar := filepath.Join(folder, "berkas")
	akar, err := os.OpenRoot(dasar)
	if err != nil {
		return err
	}
	defer akar.Close()
	var data []entri
	jumlah := map[string]int{}
	err = fs.WalkDir(akar.FS(), ".", func(nama string, item fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !item.Type().IsRegular() {
			return nil
		}
		laporTahap("Memeriksa isi dan duplikat cadangan", len(data), 0)
		info, err := item.Info()
		if err != nil {
			return err
		}
		hash, err := hashLokal(akar, nama)
		if err != nil {
			return err
		}
		jenis := strings.ToLower(strings.TrimPrefix(filepath.Ext(nama), "."))
		if jenis == "" {
			jenis = "tanpa ekstensi"
		}
		data = append(data, entri{nama, jenis, info.ModTime().Format("2006-01"), hash})
		jumlah[hash]++
		return nil
	})
	if err != nil {
		return err
	}
	sort.Slice(data, func(i, j int) bool {
		a, b := data[i], data[j]
		if a.jenis != b.jenis {
			return a.jenis < b.jenis
		}
		if a.bulan != b.bulan {
			return a.bulan > b.bulan
		}
		return a.nama < b.nama
	})
	for _, item := range data {
		tanda := ""
		if jumlah[item.hash] > 1 {
			tanda = fmt.Sprintf(" · %d salinan identik", jumlah[item.hash])
		}
		fmt.Printf("%q / %s / %q%s\n", item.jenis, item.bulan, item.nama, tanda)
	}
	return nil
}
