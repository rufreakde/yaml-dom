//go:build !windows

package main

import "os"

// enableColour reports whether the file is a terminal.
func enableColour(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
