package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/nathabonfim59/ddalus/internal/checks"
)

// startDetached launches path in its own session so it outlives ddalus.
func startDetached(path string, args ...string) error {
	cmd := exec.Command(path, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reap it whenever it exits so it never lingers as a zombie while
	// ddalus is still open; it keeps running after ddalus quits.
	go func() { _ = cmd.Wait() }()
	return nil
}

const autostartName = "ddalus-polkit-agent.desktop"

// setupPolkitAgent starts the first installed agent now and adds an XDG
// autostart entry for future logins. It returns the agent's name.
func setupPolkitAgent() (string, error) {
	if name := checks.RunningAgent(); name != "" {
		return name, nil
	}
	ag, ok := checks.InstalledAgent()
	if !ok {
		return "", errors.New("no polkit agent is installed; install one first (for example mate-polkit)")
	}
	if err := startDetached(ag.Path); err != nil {
		return "", fmt.Errorf("start %s: %w", ag.Name, err)
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return ag.Name, nil
	}
	dir := filepath.Join(cfg, "autostart")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ag.Name, nil
	}
	entry := "[Desktop Entry]\nType=Application\nName=Polkit authentication agent (" + ag.Name + ")\n" +
		"Comment=Added by ddalus so admin prompts and 1Password can ask for your fingerprint\n" +
		"Exec=" + ag.Path + "\nNoDisplay=true\nX-GNOME-Autostart-enabled=true\n"
	p := filepath.Join(dir, autostartName)
	if fi, err := os.Lstat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return ag.Name, nil // don't write through a symlink
	}
	_ = os.WriteFile(p, []byte(entry), 0o644)
	return ag.Name, nil
}

// restartOnePassword asks 1Password to quit (SIGTERM, like choosing Quit),
// waits for it to exit, then starts it again.
func restartOnePassword() error {
	pid := checks.OnePasswordPID()
	bin := "/opt/1Password/1password"
	if _, err := os.Stat(bin); err != nil {
		if p, err := exec.LookPath("1password"); err == nil {
			bin = p
		} else {
			return errors.New("1Password is not installed")
		}
	}
	if pid > 0 {
		if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
			return fmt.Errorf("ask 1Password to quit: %w", err)
		}
		deadline := time.Now().Add(15 * time.Second)
		for checks.OnePasswordPID() > 0 {
			if time.Now().After(deadline) {
				return errors.New("1Password did not quit within 15 seconds; quit it from its tray icon and start it again")
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	return startDetached(bin)
}

// sshAgentInstructions is shown when 1Password's SSH agent is off.
var sshAgentInstructions = strings.TrimSpace(`
1. Open 1Password > Settings > Developer.
2. Turn on "Use the SSH agent".
3. Store or import your SSH keys in 1Password.
`)
