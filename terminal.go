package main

import (
	"os"
	"syscall"
	"unsafe"
)

func env(k string) string { return os.Getenv(k) }

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

// termSize reports the terminal size in cells.
func termSize(fd uintptr) (w, h int, ok bool) {
	var ws winsize
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if errno != 0 || ws.Col == 0 || ws.Row == 0 {
		return 0, 0, false
	}
	return int(ws.Col), int(ws.Row), true
}

type rawState struct {
	old syscall.Termios
	fd  uintptr
}

// makeRaw puts the tty into raw mode (no echo, no line buffering, no signals)
// and returns the state needed to restore it.
func makeRaw(fd uintptr) (*rawState, error) {
	var t syscall.Termios
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TCGETS), uintptr(unsafe.Pointer(&t))); errno != 0 {
		return nil, errno
	}
	old := t
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	t.Oflag &^= syscall.OPOST
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARENB
	t.Cflag |= syscall.CS8
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TCSETS), uintptr(unsafe.Pointer(&t))); errno != 0 {
		return nil, errno
	}
	return &rawState{old: old, fd: fd}, nil
}

func (r *rawState) restore() {
	if r == nil {
		return
	}
	t := r.old
	syscall.Syscall(syscall.SYS_IOCTL, r.fd, uintptr(syscall.TCSETS), uintptr(unsafe.Pointer(&t)))
}

func isTTY(fd uintptr) bool {
	var t syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(syscall.TCGETS), uintptr(unsafe.Pointer(&t)))
	return errno == 0
}
