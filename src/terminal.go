package main

import (
	"os"
	"strconv"
	"syscall"
	"unicode"
	"unsafe"
)

type terminalSize struct{ Rows, Cols, X, Y uint16 }

func updatePanelWidth() {
	if !isTerminal(os.Stdout) {
		return
	}
	cols := 0
	var size terminalSize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&size)))
	if errno == 0 && size.Cols > 0 {
		cols = int(size.Cols)
	}
	if cols == 0 {
		if env := os.Getenv("COLUMNS"); env != "" {
			cols, _ = strconv.Atoi(env)
		}
	}
	if cols <= 0 {
		cols = 80
	}
	if cols < 24 {
		cols = 24
	}
	panelWidth = cols - 2
}

func displayWidth(s string) int {
	width := 0
	for _, r := range s {
		width += runeCellWidth(r)
	}
	return width
}

func runeCellWidth(r rune) int {
	if r == 0 || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) || r == 0x200d || (r >= 0xfe00 && r <= 0xfe0f) || (r >= 0xe0100 && r <= 0xe01ef) {
		return 0
	}
	if r >= 0x1100 && (r <= 0x115f || r == 0x2329 || r == 0x232a || (r >= 0x2e80 && r <= 0xa4cf) || (r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff) || (r >= 0xfe10 && r <= 0xfe19) || (r >= 0xfe30 && r <= 0xfe6f) || (r >= 0xff00 && r <= 0xff60) || (r >= 0xffe0 && r <= 0xffe6) || (r >= 0x1f300 && r <= 0x1faff) || (r >= 0x20000 && r <= 0x3fffd)) {
		return 2
	}
	return 1
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	var size terminalSize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
	)
	return errno == 0
}
