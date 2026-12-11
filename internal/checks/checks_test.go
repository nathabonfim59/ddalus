package checks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLastSysAuthStatus(t *testing.T) {
	log := []byte("INFO x [1P:app/lock_screen.rs:153] Sys auth status NotSetup\n" +
		"noise\nINFO y [1P:app/lock_screen.rs:153] Sys auth status Ready\n")
	if got := lastSysAuthStatus(log); got != "Ready" {
		t.Fatalf("got %q", got)
	}
	if got := lastSysAuthStatus([]byte("Sys auth status <script>\n")); got != "Other" {
		t.Fatalf("unknown status must be masked, got %q", got)
	}
	if got := lastSysAuthStatus(nil); got != "" {
		t.Fatalf("empty log: %q", got)
	}
}

func TestParseUnlockSetting(t *testing.T) {
	if b := parseUnlockSetting([]byte(`{"security.authenticatedUnlock.enabled": true}`)); b == nil || !*b {
		t.Fatal("true not parsed")
	}
	if b := parseUnlockSetting([]byte(`{"app.theme":"dark"}`)); b == nil || *b {
		t.Fatal("missing key should be false")
	}
	if b := parseUnlockSetting([]byte(`{"security.authenticatedUnlock.enabled": "yes"}`)); b != nil {
		t.Fatal("wrong type should be unknown")
	}
	if b := parseUnlockSetting([]byte(`not json`)); b != nil {
		t.Fatal("garbage should be unknown")
	}
}

func TestParseSSHDFirstMatchAndInclude(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sshd_config.d"), 0o755)
	os.WriteFile(filepath.Join(dir, "sshd_config.d", "10-hardening.conf"), []byte("PasswordAuthentication no\n"), 0o644)
	main := []byte("Include sshd_config.d/*.conf\n#PermitRootLogin yes\nPasswordAuthentication yes\nPermitRootLogin prohibit-password\nMatch User bob\n  PasswordAuthentication yes\n")
	v := parseSSHD(main, dir)
	if v["passwordauthentication"] != "no" {
		t.Fatalf("include should win (first match): %v", v)
	}
	if v["permitrootlogin"] != "prohibit-password" {
		t.Fatalf("permitrootlogin: %v", v)
	}
}

func TestRunningAgentIgnoresOtherUsers(t *testing.T) {
	proc := t.TempDir()
	p := filepath.Join(proc, "123")
	os.MkdirAll(p, 0o755)
	os.WriteFile(filepath.Join(p, "comm"), []byte("polkit-mate-aut\n"), 0o644)
	if got := runningAgentIn(proc, os.Getuid()); got != "MATE polkit" {
		t.Fatalf("own agent not found: %q", got)
	}
	if got := runningAgentIn(proc, os.Getuid()+1); got != "" {
		t.Fatalf("other user's agent counted: %q", got)
	}
}

// Live check of this machine's real state, read-only.
func TestLiveState(t *testing.T) {
	if os.Getenv("DDALUS_LIVE") != "1" {
		t.Skip("set DDALUS_LIVE=1")
	}
	for _, s := range PAM() {
		t.Logf("pam %-9s installed=%v %v src=%s err=%v", s.Service.Name, s.Installed, s.Status, s.Source, s.Err)
	}
	t.Logf("agent=%q module=%v", RunningAgent(), ModuleInstalled())
	op := OnePasswordState()
	t.Logf("1password %+v unlock=%v", op, op.UnlockEnabled != nil && *op.UnlockEnabled)
	t.Logf("ssh %+v", SSHState())
}
