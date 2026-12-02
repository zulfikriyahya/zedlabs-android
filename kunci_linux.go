package main

import (
	"os"
	"syscall"
)

func ambilKunci(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }
func lepasKunci(f *os.File)       { syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }
