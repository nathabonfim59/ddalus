// Package checks runs read-only diagnostics for the System, Integrations
// and Advanced pages. Nothing here modifies the system.
package checks

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nathabonfim59/ddalus/internal/helperapi"
	"github.com/nathabonfim59/ddalus/internal/pamconf"
)

// readLimited reads at most limit bytes of a regular file.
func readLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	return io.ReadAll(io.LimitReader(f, limit))
}

// readTail reads the last n bytes of a file (for large logs).
func readTail(path string, n int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	off := fi.Size() - n
	if off < 0 {
		off = 0
	}
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(f, n))
}

// ---------------------------------------------------------------- PAM

// PAMState is the fingerprint state of one allowlisted PAM service.
type PAMState struct {
	Service   helperapi.Service
	Installed bool // a PAM file exists for it
	Status    pamconf.Status
	Err       error
	Source    string // file that PAM actually uses
}

// PAM inspects every allowlisted service.
func PAM() []PAMState {
	out := make([]PAMState, 0, len(helperapi.Services))
	for _, s := range helperapi.Services {
		out = append(out, PAMService(s))
	}
	return out
}

// PAMService inspects one service.
func PAMService(s helperapi.Service) PAMState {
	st := PAMState{Service: s}
	etc, vendor := s.Paths()
	for _, p := range []string{etc, vendor} {
		data, err := readLimited(p, pamconf.MaxSize+1)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		st.Installed = true
		st.Source = p
		if err != nil {
			st.Err = err
			return st
		}
		st.Status, st.Err = pamconf.Inspect(data)
		return st
	}
	return st
}

// ModuleInstalled reports whether pam_fprintd.so is present.
func ModuleInstalled() bool { return helperapi.FprintdModuleInstalled() }

// ---------------------------------------------------------- lock screens

// Locker is a screen locker ddalus knows about.
type Locker struct {
	Name      string
	Binary    string
	Installed bool
	// PAM is the allowlisted service for PAM-driven lockers; empty for
	// lockers with their own fingerprint support (hyprlock) or desktops
	// that handle it themselves.
	PAM string
	// Note explains how fingerprint works for non-PAM lockers.
	Note string
}

// Lockers reports known lockers and whether each is installed.
func Lockers() []Locker {
	ls := []Locker{
		{Name: "swaylock", Binary: "swaylock", PAM: "swaylock"},
		{Name: "gtklock", Binary: "gtklock", PAM: "gtklock"},
		{Name: "waylock", Binary: "waylock", PAM: "waylock"},
		{Name: "i3lock", Binary: "i3lock", PAM: "i3lock"},
		{Name: "hyprlock", Binary: "hyprlock",
			Note: "hyprlock talks to fprintd itself. Add to ~/.config/hypr/hyprlock.conf:\n\nauth {\n    fingerprint:enabled = true\n}"},
	}
	for i := range ls {
		_, err := exec.LookPath(ls[i].Binary)
		ls[i].Installed = err == nil
	}
	return ls
}

// Desktop returns XDG_CURRENT_DESKTOP, lower-cased.
func Desktop() string { return strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")) }

// DesktopHandlesFingerprint reports whether the desktop ships its own
// fingerprint-aware lock screen and polkit agent.
func DesktopHandlesFingerprint() (bool, string) {
	d := Desktop()
	switch {
	case strings.Contains(d, "gnome"):
		return true, "GNOME uses the gdm-fingerprint PAM service for its lock screen and has a built-in polkit agent."
	case strings.Contains(d, "kde"):
		return true, "KDE Plasma uses the kde-fingerprint PAM service for its lock screen and ships polkit-kde-agent."
	case strings.Contains(d, "cosmic"):
		return true, "COSMIC ships its own polkit agent (cosmic-osd)."
	}
	return false, ""
}

// --------------------------------------------------------- polkit agents

// Agent is a known polkit authentication agent.
type Agent struct {
	Name    string
	Process string // process name (comm) or executable base name
	Path    string // where the package installs it
	Package string // Arch package name, for the guide
}

// KnownAgents lists common agents; the first installed one is used by
// "Configure for me".
var KnownAgents = []Agent{
	{"MATE polkit", "polkit-mate-aut", "/usr/lib/mate-polkit/polkit-mate-authentication-agent-1", "mate-polkit"},
	{"polkit-gnome", "polkit-gnome-au", "/usr/lib/polkit-gnome/polkit-gnome-authentication-agent-1", "polkit-gnome"},
	{"KDE polkit", "polkit-kde-auth", "/usr/lib/polkit-kde-authentication-agent-1", "polkit-kde-agent"},
	{"LXQt policykit", "lxqt-policykit-", "/usr/bin/lxqt-policykit-agent", "lxqt-policykit"},
	{"hyprpolkitagent", "hyprpolkitagent", "/usr/lib/hyprpolkitagent/hyprpolkitagent", "hyprpolkitagent"},
	{"soteria", "soteria", "/usr/bin/soteria", "soteria"},
}

// builtInAgents are desktop shells that register their own agent.
var builtInAgents = []string{"gnome-shell", "cosmic-osd", "polkit-kde-auth"}

// RunningAgent returns the name of a polkit agent process owned by the
// current user, or "" if none is running.
func RunningAgent() string {
	return runningAgentIn("/proc", os.Getuid())
}

func runningAgentIn(proc string, uid int) string {
	ents, err := os.ReadDir(proc)
	if err != nil {
		return ""
	}
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		dir := filepath.Join(proc, e.Name())
		if owner(dir) != uid {
			continue
		}
		comm, err := readLimited(filepath.Join(dir, "comm"), 64)
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(comm))
		for _, a := range KnownAgents {
			if name == a.Process {
				return a.Name
			}
		}
		for _, b := range builtInAgents {
			if name == b {
				return b
			}
		}
	}
	return ""
}

// InstalledAgent returns the first known agent present on disk.
func InstalledAgent() (Agent, bool) {
	for _, a := range KnownAgents {
		if fi, err := os.Stat(a.Path); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return a, true
		}
	}
	return Agent{}, false
}

// --------------------------------------------------------------- 1Password

// OnePassword describes the 1Password desktop app's system-unlock state.
type OnePassword struct {
	Installed     bool
	Running       bool
	PolicyPresent bool // its polkit action file is installed
	// UnlockEnabled is Settings → Security → "Unlock using system
	// authentication" (nil when the settings file could not be read).
	UnlockEnabled *bool
	// SysAuthStatus is the last "Sys auth status X" logged by the app:
	// "Ready" means fingerprint unlock is armed.
	SysAuthStatus string
	SSHAgentSock  bool // ~/.1password/agent.sock exists
}

const onePasswordPolicy = "/usr/share/polkit-1/actions/com.1password.1Password.policy"

// OnePasswordState inspects 1Password without touching its data.
func OnePasswordState() OnePassword {
	var s OnePassword
	for _, p := range []string{"/opt/1Password/1password", "/usr/bin/1password"} {
		if _, err := os.Stat(p); err == nil {
			s.Installed = true
			break
		}
	}
	_, err := os.Stat(onePasswordPolicy)
	s.PolicyPresent = err == nil
	s.Running = OnePasswordPID() > 0

	home, _ := os.UserHomeDir()
	cfg := filepath.Join(home, ".config", "1Password")
	if data, err := readLimited(filepath.Join(cfg, "settings", "settings.json"), 1<<20); err == nil {
		s.UnlockEnabled = parseUnlockSetting(data)
	}
	if data, err := readTail(filepath.Join(cfg, "logs", "1Password_rCURRENT.log"), 512<<10); err == nil {
		s.SysAuthStatus = lastSysAuthStatus(data)
	}
	if fi, err := os.Stat(filepath.Join(home, ".1password", "agent.sock")); err == nil && fi.Mode()&os.ModeSocket != 0 {
		s.SSHAgentSock = true
	}
	return s
}

func parseUnlockSetting(data []byte) *bool {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return nil
	}
	raw, ok := m["security.authenticatedUnlock.enabled"]
	if !ok {
		f := false
		return &f
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil
	}
	return &b
}

var sysAuthStatuses = map[string]bool{"Ready": true, "NotReady": true, "NotSetup": true, "Unavailable": true, "Disabled": true}

func lastSysAuthStatus(log []byte) string {
	const needle = "Sys auth status "
	last := ""
	sc := bufio.NewScanner(bytes.NewReader(log))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		i := strings.LastIndex(line, needle)
		if i < 0 {
			continue
		}
		word := strings.Fields(line[i+len(needle):])
		if len(word) > 0 {
			w := word[0]
			if sysAuthStatuses[w] {
				last = w
			} else if len(w) <= 32 {
				last = "Other"
			}
		}
	}
	return last
}

// OnePasswordPID returns the main 1Password process owned by this user.
func OnePasswordPID() int {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	uid := os.Getuid()
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		dir := filepath.Join("/proc", e.Name())
		if owner(dir) != uid {
			continue
		}
		cmd, err := readLimited(filepath.Join(dir, "cmdline"), 4096)
		if err != nil || len(cmd) == 0 {
			continue
		}
		args := strings.Split(strings.TrimRight(string(cmd), "\x00"), "\x00")
		if filepath.Base(args[0]) != "1password" {
			continue
		}
		helperProc := false
		for _, a := range args[1:] {
			if strings.HasPrefix(a, "--type=") {
				helperProc = true
			}
		}
		if !helperProc {
			return pid
		}
	}
	return 0
}

// ---------------------------------------------------------------- SSH

// SSH summarises remote-access posture for the Advanced page.
type SSH struct {
	ServerInstalled bool
	ServerActive    bool
	// Effective-ish values from sshd_config (first match wins, like sshd;
	// Match blocks are ignored). Empty means "default".
	PasswordAuth   string
	KbdInteractive string
	PermitRoot     string
	ConfigReadable bool
	// IdentityAgent1P is true if ~/.ssh/config points at 1Password's agent.
	IdentityAgent1P bool
}

// SSHState inspects SSH configuration.
func SSHState() SSH {
	var s SSH
	if _, err := os.Stat("/usr/bin/sshd"); err == nil {
		s.ServerInstalled = true
	} else if _, err := os.Stat("/usr/sbin/sshd"); err == nil {
		s.ServerInstalled = true
	}
	if s.ServerInstalled {
		for _, unit := range []string{"sshd.service", "ssh.service", "sshd.socket", "ssh.socket"} {
			out, err := exec.Command("systemctl", "is-active", "--quiet", unit).CombinedOutput()
			_ = out
			if err == nil {
				s.ServerActive = true
				break
			}
		}
	}
	if data, err := readLimited("/etc/ssh/sshd_config", 256<<10); err == nil {
		s.ConfigReadable = true
		vals := parseSSHD(data, "/etc/ssh")
		s.PasswordAuth = vals["passwordauthentication"]
		s.KbdInteractive = vals["kbdinteractiveauthentication"]
		s.PermitRoot = vals["permitrootlogin"]
	}
	home, _ := os.UserHomeDir()
	if data, err := readLimited(filepath.Join(home, ".ssh", "config"), 256<<10); err == nil {
		s.IdentityAgent1P = strings.Contains(string(data), ".1password/agent.sock")
	}
	return s
}

// parseSSHD returns the first value of each keyword (sshd semantics),
// following Include directives one level deep within baseDir.
func parseSSHD(data []byte, baseDir string) map[string]string {
	vals := map[string]string{}
	var walk func([]byte, int)
	walk = func(b []byte, depth int) {
		sc := bufio.NewScanner(bytes.NewReader(b))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			key := strings.ToLower(f[0])
			if key == "match" {
				return // conditional blocks: stop, like a conservative reader
			}
			if key == "include" && depth == 0 {
				for _, pat := range f[1:] {
					if !filepath.IsAbs(pat) {
						pat = filepath.Join(baseDir, pat)
					}
					matches, _ := filepath.Glob(pat)
					for _, m := range matches {
						if inc, err := readLimited(m, 256<<10); err == nil {
							walk(inc, depth+1)
						}
					}
				}
				continue
			}
			if _, seen := vals[key]; !seen {
				vals[key] = strings.ToLower(f[1])
			}
		}
	}
	walk(data, 0)
	return vals
}

// ---------------------------------------------------------------- helpers

func owner(dir string) int {
	fi, err := os.Stat(dir)
	if err != nil {
		return -1
	}
	return statUID(fi)
}
