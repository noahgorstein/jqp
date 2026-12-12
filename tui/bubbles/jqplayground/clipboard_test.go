package jqplayground

import (
	"testing"
)

func TestIsWSL(t *testing.T) {
	if isWSL() {
		t.Error("expected isWSL() to be false on a non-WSL machine")
	}

	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	if !isWSL() {
		t.Error("expected isWSL() to be true when WSL_DISTRO_NAME is set")
	}
}
