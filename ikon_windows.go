package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"gioui.org/app"
)

func aturIkonJendela(peristiwa app.ViewEvent) {
	jendela, benar := peristiwa.(app.Win32ViewEvent)
	if !benar || jendela.HWND == 0 {
		return
	}
	aplikasi, err := os.Executable()
	if err != nil {
		return
	}
	alamat, err := syscall.UTF16PtrFromString(filepath.Join(filepath.Dir(aplikasi), "zedlabs-android.ico"))
	if err != nil {
		return
	}
	pustaka := syscall.NewLazyDLL("user32.dll")
	muat := pustaka.NewProc("LoadImageW")
	kirim := pustaka.NewProc("PostMessageW")
	for jenis, ukuran := range []uintptr{16, 32} {
		const gambarIkon = 1
		const dariBerkas = 0x10
		const setIkon = 0x80
		ikon, _, _ := muat.Call(0, uintptr(unsafe.Pointer(alamat)), gambarIkon, ukuran, ukuran, dariBerkas)
		if ikon != 0 {
			kirim.Call(jendela.HWND, setIkon, uintptr(jenis), ikon)
		}
	}
}
