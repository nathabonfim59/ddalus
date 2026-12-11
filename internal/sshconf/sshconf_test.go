package sshconf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigurePrependsOnce(t *testing.T) {
	in := []byte("Host work\n    HostName work.example\n")
	out, changed := Configure(in)
	if !changed || !strings.HasPrefix(string(out), Block) || !strings.HasSuffix(string(out), string(in)) {
		t.Fatalf("bad output:\n%s", out)
	}
	if _, changed := Configure(out); changed {
		t.Fatal("second Configure changed the file")
	}
}

func TestApplyNewAndExisting(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".ssh", "config")
	res, err := Apply(p)
	if err != nil || !res.Changed || res.Backup != "" {
		t.Fatalf("new file: %+v %v", res, err)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
	if fi, _ := os.Stat(filepath.Dir(p)); fi.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v", fi.Mode())
	}

	os.WriteFile(p, []byte("Host a\n"), 0o600)
	res, err = Apply(p)
	if err != nil || !res.Changed || res.Backup == "" {
		t.Fatalf("existing: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(res.Backup); string(b) != "Host a\n" {
		t.Fatalf("backup %q", b)
	}
	if res, _ := Apply(p); res.Changed {
		t.Fatal("not idempotent")
	}
}

func TestApplyRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	os.WriteFile(real, []byte("Host a\n"), 0o600)
	link := filepath.Join(dir, "config")
	os.Symlink(real, link)
	if _, err := Apply(link); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("symlink accepted: %v", err)
	}
	if b, _ := os.ReadFile(real); string(b) != "Host a\n" {
		t.Fatal("target modified")
	}
}
