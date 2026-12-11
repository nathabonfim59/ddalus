package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestSealedCopyRunsAndIsImmutable(t *testing.T) {
	script := filepath.Join(t.TempDir(), "h")
	os.WriteFile(script, []byte("#!/bin/sh\necho sealed-ok \"$@\"\n"), 0o755)
	p, release, err := sealedCopy(script)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	// Changing the source afterwards must not affect what runs.
	os.WriteFile(script, []byte("#!/bin/sh\necho tampered\n"), 0o755)
	out, err := exec.Command(p, "x").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "sealed-ok x" {
		t.Fatalf("exec sealed copy: %q %v", out, err)
	}

	// Writing through the /proc path must fail: the memfd is sealed.
	if f, err := os.OpenFile(p, os.O_WRONLY, 0); err == nil {
		_, werr := f.Write([]byte("x"))
		f.Close()
		if werr == nil {
			t.Fatal("write to sealed memfd succeeded")
		}
	}
	fd := 0
	if err := fdFromPath(p, &fd); err == nil {
		if err := unix.Ftruncate(fd, 0); err == nil {
			t.Fatal("truncate of sealed memfd succeeded")
		}
	}
}

func fdFromPath(p string, fd *int) error {
	i := strings.LastIndexByte(p, '/')
	n := 0
	for _, c := range p[i+1:] {
		n = n*10 + int(c-'0')
	}
	*fd = n
	return nil
}
