package jqplayground

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeClip puts a stand-in clip.exe alone on PATH, and returns the file
// it saves what it is given to.
func fakeClip(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	got := filepath.Join(dir, "got")
	script := "#!/bin/sh\nexec /bin/cat > '" + got + "'\n"
	//nolint:gosec // the stand-in clip.exe must be executable
	if err := os.WriteFile(filepath.Join(dir, "clip.exe"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return got
}

func TestWSLClipboard(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in clip.exe is a shell script")
	}
	got := fakeClip(t)
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	if err := writeClipboard(`{"name":"café 😀"}`); err != nil {
		t.Fatal(err)
	}
	want := []byte{0xFF, 0xFE, '{', 0, '"', 0}
	if b, _ := os.ReadFile(got); !bytes.HasPrefix(b, want) || len(b) != 2+2*18 {
		t.Fatalf("clip.exe got % x; want UTF-16LE after a byte order mark, 18 units", b)
	}
}

func TestUTF16LE(t *testing.T) {
	text := "a\u00e9\U0001F600\uFFFD\xff"
	want := []byte{0xFF, 0xFE, 'a', 0, 0xE9, 0, 0x3D, 0xD8, 0x00, 0xDE, 0xFD, 0xFF, 0xFD, 0xFF}
	if got := utf16LE(text); !bytes.Equal(got, want) {
		t.Fatalf("got % x; want % x", got, want)
	}
}
