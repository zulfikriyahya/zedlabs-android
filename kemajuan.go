package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const penandaKemajuan = "ZEDLABS-KEMAJUAN "
const namaStatusPantau = ".status-pantau.json"

type kemajuan struct {
	Tahap      string
	Diproses   int
	Total      int
	Byte       int64
	TotalByte  int64
	Aktif      bool
	Diperbarui time.Time
}

var laporKemajuan = func(kemajuan) {}
var tahapBerjalan kemajuan

func aktifkanKemajuanPanel() {
	if os.Getenv("ZEDLABS_KEMAJUAN") != "1" {
		return
	}
	var terakhir time.Time
	var tahap string
	laporKemajuan = func(kabar kemajuan) {
		sekarang := time.Now()
		berkasTersalin := kabar.TotalByte > 0 && kabar.Byte >= kabar.TotalByte
		if kabar.Tahap == tahap && sekarang.Sub(terakhir) < 200*time.Millisecond && !berkasTersalin {
			return
		}
		terakhir, tahap = sekarang, kabar.Tahap
		data, err := json.Marshal(kabar)
		if err == nil {
			fmt.Printf("%s%s\n", penandaKemajuan, data)
		}
	}
}

func laporTahap(tahap string, diproses, total int) {
	tahapBerjalan = kemajuan{Tahap: tahap, Diproses: diproses, Total: total, Aktif: true}
	laporKemajuan(tahapBerjalan)
}

func jalankanPelaporPantau(folder string) {
	var mu sync.Mutex
	status := kemajuan{Tahap: "Memeriksa sambungan USB", Aktif: true}
	laporKemajuan = func(kabar kemajuan) {
		mu.Lock()
		status = kabar
		mu.Unlock()
	}
	go func() {
		tik := time.NewTicker(time.Second)
		defer tik.Stop()
		for {
			mu.Lock()
			kabar := status
			mu.Unlock()
			kabar.Diperbarui = time.Now()
			tulisStatusPantau(folder, kabar)
			<-tik.C
		}
	}()
}

func tulisStatusPantau(folder string, status kemajuan) {
	data, err := json.Marshal(status)
	if err != nil {
		return
	}
	sementara := filepath.Join(folder, namaStatusPantau+".tmp")
	if err := os.WriteFile(sementara, data, 0600); err == nil {
		_ = os.Rename(sementara, filepath.Join(folder, namaStatusPantau))
	}
}

func bacaStatusPantau(folder string, sekarang time.Time) kemajuan {
	kabar := kemajuan{Tahap: "Pemantau otomatis belum melaporkan status"}
	data, err := os.ReadFile(filepath.Join(folder, namaStatusPantau))
	if err == nil && len(data) <= 4096 {
		var status kemajuan
		if json.Unmarshal(data, &status) == nil && sekarang.Sub(status.Diperbarui) < 8*time.Second && status.Tahap != "" {
			kabar = status
		}
	}
	return kabar
}

type penghitungTransfer struct {
	info kemajuan
}

func hitungTransfer(ukuran int64) *penghitungTransfer {
	info := tahapBerjalan
	info.TotalByte = ukuran
	return &penghitungTransfer{info: info}
}

func (p *penghitungTransfer) Write(data []byte) (int, error) {
	p.info.Byte += int64(len(data))
	if p.info.Aktif && p.info.TotalByte > 0 {
		laporKemajuan(p.info)
	}
	return len(data), nil
}

func (k kemajuan) ringkas() string {
	teks := k.Tahap
	if k.Total > 0 {
		teks += fmt.Sprintf("  ·  %d / %d berkas", k.Diproses, k.Total)
	} else if k.Diproses > 0 {
		teks += fmt.Sprintf("  ·  %d berkas", k.Diproses)
	}
	if k.TotalByte > 0 {
		teks += fmt.Sprintf("  ·  %s / %s", ukuranTransfer(k.Byte), ukuranTransfer(k.TotalByte))
	}
	return teks
}

func (k kemajuan) fraksi() float32 {
	fraksiBerkas := float32(k.Diproses)
	if k.TotalByte > 0 {
		fraksiBerkas += min(1, float32(k.Byte)/float32(k.TotalByte))
	}
	return fraksiBerkas / float32(k.Total)
}

func ukuranTransfer(jumlah int64) string {
	switch {
	case jumlah >= 1<<30:
		return fmt.Sprintf("%.1f GiB", float64(jumlah)/(1<<30))
	case jumlah >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(jumlah)/(1<<20))
	case jumlah >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(jumlah)/(1<<10))
	default:
		return fmt.Sprintf("%d B", jumlah)
	}
}
