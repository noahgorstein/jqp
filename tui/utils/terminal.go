//nolint:revive // utils is an acceptable package name for shared utilities
package utils

import (
	"os"
	"runtime"
	"sync"

	"github.com/charmbracelet/colorprofile"
)

var colorProfileChromaTerminal = map[colorprofile.Profile]string{
	colorprofile.ASCII:     "terminal",
	colorprofile.ANSI:      "terminal16",
	colorprofile.ANSI256:   "terminal256",
	colorprofile.TrueColor: "terminal16m",
}

// returns a string used for chroma syntax highlighting. Detection makes
// system calls and highlighting asks once per line, so it runs only once.
var getTerminalColorSupport = sync.OnceValue(func() string {
	// The UI is drawn on the terminal even when stdout is piped.
	out := os.Stdout
	if tty, err := OpenTerminal(); err == nil {
		defer tty.Close()
		out = tty
	}
	if chroma, ok := colorProfileChromaTerminal[colorprofile.Detect(out, os.Environ())]; ok {
		return chroma
	}
	return "terminal"
})

// OpenTerminal opens the terminal itself, to draw on when stdout isn't it.
// It is opened for reading too, which Windows needs to treat it as a
// console.
func OpenTerminal() (*os.File, error) {
	name := "/dev/tty"
	if runtime.GOOS == "windows" {
		name = "CONOUT$"
	}
	return os.OpenFile(name, os.O_RDWR, 0)
}
