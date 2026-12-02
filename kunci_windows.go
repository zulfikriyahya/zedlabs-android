package main

import (
	"os"
	"syscall"
	"unsafe"
)

var intiWindows = syscall.NewLazyDLL("kernel32.dll")
var lockFile = intiWindows.NewProc("LockFileEx")
var unlockFile = intiWindows.NewProc("UnlockFileEx")

func ambilKunci(f *os.File) error {
	var posisi syscall.Overlapped
	hasil, _, err := lockFile.Call(f.Fd(), 3, 0, 1, 0, uintptr(unsafe.Pointer(&posisi)))
	if hasil == 0 {
		return err
	}
	return nil
}
func lepasKunci(f *os.File) {
	var posisi syscall.Overlapped
	unlockFile.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&posisi)))
}
