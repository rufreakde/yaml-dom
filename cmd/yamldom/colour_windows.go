package main

import (
	"os"
	"syscall"
	"unsafe"
)

// enableColour switches a Windows console to understand colour codes. It
// reports false when the file is not a console that can.
func enableColour(f *os.File) bool {
	const virtualTerminal = 0x0004
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var mode uint32
	if r, _, _ := kernel.NewProc("GetConsoleMode").Call(f.Fd(), uintptr(unsafe.Pointer(&mode))); r == 0 {
		return false
	}
	r, _, _ := kernel.NewProc("SetConsoleMode").Call(f.Fd(), uintptr(mode|virtualTerminal))
	return r != 0
}
