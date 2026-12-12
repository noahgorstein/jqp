//nolint:revive // utils is an acceptable package name for shared utilities
package utils

import (
	"os"

	"github.com/charmbracelet/colorprofile"
)

var colorProfileChromaTerminal = map[colorprofile.Profile]string{
	colorprofile.ASCII:     "terminal",
	colorprofile.ANSI:      "terminal16",
	colorprofile.ANSI256:   "terminal256",
	colorprofile.TrueColor: "terminal16m",
}

// returns a string used for chroma syntax highlighting
func getTerminalColorSupport() string {
	if chroma, ok := colorProfileChromaTerminal[colorprofile.Detect(os.Stdout, os.Environ())]; ok {
		return chroma
	}
	return "terminal"
}
