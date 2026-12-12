package ui

import "golang.org/x/sys/unix"

// ioctl request that reads the termios of a terminal.
const (
	termGet = unix.TIOCGETA
)
