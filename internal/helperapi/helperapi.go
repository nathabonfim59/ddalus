// Package helperapi is the contract between the unprivileged ddalus GUI
// and the root helper (ddalus-helper, started through pkexec). It is kept
// tiny and dependency-free: the helper must not link the GUI toolkit.
package helperapi

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Service is a PAM service ddalus may edit. The helper accepts nothing
// outside this list — it never takes a path from the caller.
type Service struct {
	Name  string // file name under /etc/pam.d
	Label string // shown in the UI
	// Timeout passed to pam_fprintd; short for interactive prompts so the
	// password fallback is not far away.
	Timeout int
}

// Services is the allowlist, in UI order.
var Services = []Service{
	{Name: "sudo", Label: "sudo", Timeout: 10},
	{Name: "polkit-1", Label: "Admin prompts (polkit)", Timeout: 10},
	{Name: "swaylock", Label: "swaylock", Timeout: 0},
	{Name: "gtklock", Label: "gtklock", Timeout: 0},
	{Name: "waylock", Label: "waylock", Timeout: 0},
	{Name: "i3lock", Label: "i3lock", Timeout: 0},
}

// Lookup returns the allowlisted service named name.
func Lookup(name string) (Service, bool) {
	for _, s := range Services {
		if s.Name == name {
			return s, true
		}
	}
	return Service{}, false
}

// Directories PAM reads, highest priority first. /etc overrides the
// distribution's vendor directory.
const (
	EtcDir    = "/etc/pam.d"
	VendorDir = "/usr/lib/pam.d"
	BackupDir = "/var/lib/ddalus/backups"
)

// ModuleDirs are where distributions install PAM modules.
var ModuleDirs = []string{
	"/usr/lib/security",
	"/usr/lib64/security",
	"/lib/security",
	"/lib64/security",
	"/usr/lib/x86_64-linux-gnu/security",
	"/lib/x86_64-linux-gnu/security",
	"/usr/lib/aarch64-linux-gnu/security",
}

// FprintdModuleInstalled reports whether pam_fprintd.so exists.
func FprintdModuleInstalled() bool {
	for _, d := range ModuleDirs {
		if fi, err := os.Stat(filepath.Join(d, "pam_fprintd.so")); err == nil && fi.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// Paths returns the /etc and vendor locations for a service.
func (s Service) Paths() (etc, vendor string) {
	return filepath.Join(EtcDir, s.Name), filepath.Join(VendorDir, s.Name)
}

// Action is what the GUI asks the helper to do.
type Action string

const (
	ActionEnable  Action = "enable"
	ActionDisable Action = "disable"
	// ActionCheck changes nothing: it proves the helper can run as root.
	ActionCheck Action = "check"
)

// Response is the single JSON line the helper prints on stdout.
type Response struct {
	OK      bool   `json:"ok"`
	Changed bool   `json:"changed"`
	Backup  string `json:"backup,omitempty"`
	Removed bool   `json:"removed,omitempty"` // /etc override deleted, vendor file applies again
	Error   string `json:"error,omitempty"`
}

// maxResponse bounds how much helper output the GUI will read.
const maxResponse = 4096

// DecodeResponse parses helper stdout.
func DecodeResponse(r io.Reader) (Response, error) {
	var resp Response
	dec := json.NewDecoder(io.LimitReader(r, maxResponse))
	if err := dec.Decode(&resp); err != nil {
		return Response{}, fmt.Errorf("helper returned no valid response: %w", err)
	}
	return resp, nil
}
