package helper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nathabonfim59/ddalus/internal/helperapi"
)

const vendorPolkit = "#%PAM-1.0\n\nauth       include      system-auth\naccount    include      system-auth\n"
const etcSudo = "#%PAM-1.0\nauth\t\tinclude\t\tsystem-auth\naccount\t\tinclude\t\tsystem-auth\n"

func setup(t *testing.T) Config {
	t.Helper()
	root := t.TempDir()
	cfg := Config{
		EtcDir:          filepath.Join(root, "etc"),
		VendorDir:       filepath.Join(root, "vendor"),
		BackupDir:       filepath.Join(root, "backups"),
		ModuleInstalled: func() bool { return true },
	}
	for _, d := range []string{cfg.EtcDir, cfg.VendorDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(cfg.VendorDir, "polkit-1"), vendorPolkit)
	write(t, filepath.Join(cfg.EtcDir, "sudo"), etcSudo)
	return cfg
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestEnableDisableEtcFile(t *testing.T) {
	cfg := setup(t)
	r := Run(cfg, helperapi.ActionEnable, "sudo")
	if !r.OK || !r.Changed || r.Backup == "" {
		t.Fatalf("enable: %+v", r)
	}
	if got := read(t, r.Backup); got != etcSudo {
		t.Fatalf("backup content wrong: %q", got)
	}
	if fi, _ := os.Stat(r.Backup); fi.Mode().Perm() != 0o600 {
		t.Fatalf("backup mode %v", fi.Mode())
	}
	if !strings.Contains(read(t, filepath.Join(cfg.EtcDir, "sudo")), "pam_fprintd.so timeout=10") {
		t.Fatal("rule not written")
	}
	if fi, _ := os.Stat(filepath.Join(cfg.EtcDir, "sudo")); fi.Mode().Perm() != 0o644 {
		t.Fatalf("target mode %v", fi.Mode())
	}
	// Idempotent.
	if r := Run(cfg, helperapi.ActionEnable, "sudo"); !r.OK || r.Changed {
		t.Fatalf("second enable: %+v", r)
	}
	if r := Run(cfg, helperapi.ActionDisable, "sudo"); !r.OK || !r.Changed || r.Removed {
		t.Fatalf("disable: %+v", r)
	}
	if got := read(t, filepath.Join(cfg.EtcDir, "sudo")); got != etcSudo {
		t.Fatalf("not restored: %q", got)
	}
	// No temp files left behind.
	ents, _ := os.ReadDir(cfg.EtcDir)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".ddalus-") {
			t.Fatalf("temp file left: %s", e.Name())
		}
	}
}

func TestVendorOverrideCreatedAndRemoved(t *testing.T) {
	cfg := setup(t)
	r := Run(cfg, helperapi.ActionEnable, "polkit-1")
	if !r.OK || !r.Changed || r.Backup != "" {
		t.Fatalf("enable from vendor: %+v", r)
	}
	if !strings.Contains(read(t, filepath.Join(cfg.EtcDir, "polkit-1")), "pam_fprintd.so") {
		t.Fatal("override not created")
	}
	if got := read(t, filepath.Join(cfg.VendorDir, "polkit-1")); got != vendorPolkit {
		t.Fatal("vendor file was modified")
	}
	r = Run(cfg, helperapi.ActionDisable, "polkit-1")
	if !r.OK || !r.Removed {
		t.Fatalf("disable should drop override: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(cfg.EtcDir, "polkit-1")); !os.IsNotExist(err) {
		t.Fatal("override still present")
	}
}

func TestRefusesNonAllowlisted(t *testing.T) {
	cfg := setup(t)
	for _, name := range []string{"login", "../sudo", "/etc/pam.d/sudo", "sudo\x00", "", "system-auth"} {
		if r := Run(cfg, helperapi.ActionEnable, name); r.OK {
			t.Errorf("%q accepted", name)
		}
	}
	if r := Run(cfg, helperapi.Action("rm"), "sudo"); r.OK {
		t.Error("unknown action accepted")
	}
}

func TestRefusesSymlink(t *testing.T) {
	cfg := setup(t)
	target := filepath.Join(t.TempDir(), "elsewhere")
	write(t, target, etcSudo)
	os.Remove(filepath.Join(cfg.EtcDir, "sudo"))
	if err := os.Symlink(target, filepath.Join(cfg.EtcDir, "sudo")); err != nil {
		t.Fatal(err)
	}
	r := Run(cfg, helperapi.ActionEnable, "sudo")
	if r.OK || !strings.Contains(r.Error, "symlink") {
		t.Fatalf("symlink not refused: %+v", r)
	}
	if read(t, target) != etcSudo {
		t.Fatal("symlink target modified")
	}
}

func TestRefusesWithoutModule(t *testing.T) {
	cfg := setup(t)
	cfg.ModuleInstalled = func() bool { return false }
	if r := Run(cfg, helperapi.ActionEnable, "sudo"); r.OK {
		t.Fatal("enabled without pam_fprintd installed")
	}
	// Disabling must still work so users can always back out.
	if r := Run(cfg, helperapi.ActionDisable, "sudo"); !r.OK {
		t.Fatalf("disable blocked: %+v", r)
	}
}

func TestMissingService(t *testing.T) {
	cfg := setup(t)
	if r := Run(cfg, helperapi.ActionEnable, "gtklock"); r.OK {
		t.Fatal("enabled a service that is not installed")
	}
}

func TestRefusesDirectoryTarget(t *testing.T) {
	cfg := setup(t)
	os.Remove(filepath.Join(cfg.EtcDir, "sudo"))
	os.Mkdir(filepath.Join(cfg.EtcDir, "sudo"), 0o755)
	if r := Run(cfg, helperapi.ActionEnable, "sudo"); r.OK {
		t.Fatal("directory target accepted")
	}
}
