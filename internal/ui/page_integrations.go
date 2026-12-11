package ui

import (
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/checks"
	"github.com/nathabonfim59/ddalus/internal/helperapi"
)

func (a *App) onePasswordCard() fyne.CanvasObject {
	op := checks.OnePasswordState()
	if !op.Installed {
		return card(titleRow("1Password", newChip("Not installed", lvOff)),
			muted("Install the 1Password desktop app to unlock your vault with a touch."))
	}
	polkit := checks.PAMService(mustService("polkit-1"))
	agent := checks.RunningAgent()
	unlockOn := op.UnlockEnabled != nil && *op.UnlockEnabled
	ready := op.SysAuthStatus == "Ready"

	c := newChip("Needs setup", lvWarn)
	if ready && unlockOn {
		c.Set("Ready", lvOK)
	}

	steps := checklist(
		checkRow(op.PolicyPresent, "1Password's polkit rule is installed"),
		checkRow(agent != "", "Authentication dialog agent is running"+suffix(agent)),
		checkRow(polkit.Status.Enabled, "Admin prompts (polkit) accept your fingerprint"),
		checkRow(unlockOn, "Settings > Security > “Unlock using system authentication” is enabled"),
		checkRow(ready, "1Password reports fingerprint unlock as ready"+statusSuffix(op.SysAuthStatus)),
	)

	configure := widget.NewButton("Set up for me", func() { a.configureOnePassword(op, polkit.Status.Enabled, agent) })
	configure.Importance = widget.HighImportance
	restart := widget.NewButton("Restart 1Password", func() {
		go func() {
			err := restartOnePassword()
			fyne.Do(func() {
				if err != nil {
					a.showError("1Password", err)
					return
				}
				dialog.ShowInformation("1Password", "1Password restarted. Unlock it once with your account password, then lock it (Ctrl+Shift+L) — your fingerprint will work from then on.", a.win)
			})
		}()
	})

	trouble := guide("Troubleshooting: still asking for password?",
		body(strings.TrimSpace(`
1Password requires one password unlock after each restart (the unlock secret stays in memory and clears on quit).

If the lock screen still only shows a password field:`)),
		body(strings.TrimSpace(`
1. In 1Password, open Settings > Security and toggle “Unlock using system authentication” off, then on.
2. Quit 1Password completely (tray icon > Quit, or press Restart 1Password above).
3. Start it, unlock once with your password, then lock with Ctrl+Shift+L.
4. Click the fingerprint icon if no prompt appears, then touch your sensor.`)),
		muted("Tip: ddalus checks ~/.config/1Password/logs/1Password_rCURRENT.log for “Sys auth status: Ready”."),
	)

	buttons := container.NewHBox(restart)
	if !(ready && unlockOn && polkit.Status.Enabled && agent != "") {
		buttons = container.NewHBox(configure, restart)
	}
	return card(titleRow("1Password", c),
		muted("Unlock your vault with a touch through system authentication."),
		steps,
		buttons,
		trouble)
}

func suffix(s string) string {
	if s == "" {
		return ""
	}
	return " (" + s + ")"
}

func statusSuffix(s string) string {
	if s == "" {
		return " (not logged yet)"
	}
	return " (" + s + ")"
}

func mustService(name string) helperapi.Service {
	s, _ := helperapi.Lookup(name)
	return s
}

// configureOnePassword fixes what ddalus can fix and explains the rest.
func (a *App) configureOnePassword(op checks.OnePassword, polkitOn bool, agent string) {
	go func() {
		var done []string
		var problems []string
		if agent == "" {
			if name, err := setupPolkitAgent(); err != nil {
				problems = append(problems, "Polkit agent: "+err.Error())
			} else {
				done = append(done, "Started "+name+" and added it to autostart.")
			}
		}
		if !polkitOn {
			if _, err := runHelper(context.Background(), helperapi.ActionEnable, "polkit-1"); err != nil {
				problems = append(problems, "Admin prompts: "+friendly(err))
			} else {
				done = append(done, "Admin prompts (polkit) now accept your fingerprint.")
			}
		}
		fyne.Do(func() {
			var sb strings.Builder
			for _, d := range done {
				sb.WriteString("✓ " + d + "\n")
			}
			for _, p := range problems {
				sb.WriteString("✗ " + p + "\n")
			}
			if sb.Len() > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString("Finish in 1Password:\n\n" +
				"1. Settings > Security > toggle “Unlock using system authentication” off, then on.\n" +
				"2. Press “Restart 1Password” here.\n" +
				"3. Unlock once with your password, then lock (Ctrl+Shift+L) and touch the sensor.")
			dialog.ShowCustom("1Password", "OK", container.NewPadded(body(sb.String())), a.win)
			a.reload()
		})
	}()
}

func (a *App) bitwardenCard() fyne.CanvasObject {
	return card(titleRow("Bitwarden", newChip("Coming soon", lvSoon)),
		muted("Fingerprint unlock for the Bitwarden desktop app is planned for a future release."))
}

// --------------------------------------------------------- SSH & Security

func (a *App) advancedPage() fyne.CanvasObject {
	refresh := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), a.reload)
	refresh.Importance = widget.LowImportance

	return container.NewBorder(
		pageHeader("SSH & Security", "Approve SSH keys with your fingerprint and review remote access.", refresh),
		nil, nil, nil,
		scrollPage(cards(
			sectionLabel("SSH keys"),
			a.sshAgentCard(),
			sectionLabel("Remote access"),
			a.sshServerCard(),
			infoBanner(
				"Remote sudo stays password-only",
				"Over SSH, sudo always asks for your password. You aren't at the computer, so a password keeps remote sessions safe.",
			),
			vSpacer(12),
		)),
	)
}

func (a *App) sshAgentCard() fyne.CanvasObject {
	op := checks.OnePasswordState()
	ssh := checks.SSHState()
	c := newChip("Off", lvOff)
	if op.SSHAgentSock && ssh.IdentityAgent1P {
		c.Set("On", lvOK)
	}

	var actionBtn fyne.CanvasObject
	if op.SSHAgentSock && !ssh.IdentityAgent1P {
		btn := widget.NewButton("Set up for me", a.configureSSHAgent)
		btn.Importance = widget.HighImportance
		actionBtn = btn
	}

	objs := []fyne.CanvasObject{
		titleActionRow("Approve SSH keys with your fingerprint", c, actionBtn),
		muted("Keep SSH keys in 1Password so git and ssh ask for your fingerprint on every use, without storing private keys on disk."),
		checklist(
			checkRow(op.Installed, "1Password is installed"),
			checkRow(op.SSHAgentSock, "1Password SSH agent is enabled (~/.1password/agent.sock)"),
			checkRow(ssh.IdentityAgent1P, "~/.ssh/config points to 1Password"),
		),
		guide("Manual setup",
			body(sshAgentInstructions),
			muted("Then add this to the top of ~/.ssh/config:"),
			codeBlock("Host *\n    IdentityAgent ~/.1password/agent.sock"),
			muted("If you manage dotfiles (chezmoi, stow…), add it to your dotfiles source instead."),
		),
	}
	return card(objs...)
}

func (a *App) sshServerCard() fyne.CanvasObject {
	s := checks.SSHState()
	if !s.ServerInstalled {
		return card(titleRow("SSH server", newChip("Not installed", lvOff)),
			muted("No SSH server is installed — remote logins to this computer are off."))
	}
	c := newChip("Stopped", lvOff)
	if s.ServerActive {
		c.Set("Running", lvInfo)
	}
	pwOff := s.PasswordAuth == "no"
	kbdOff := s.KbdInteractive == "no"
	rootOK := s.PermitRoot == "" || s.PermitRoot == "no" || s.PermitRoot == "prohibit-password" || s.PermitRoot == "without-password"
	if s.ServerActive && !(pwOff && rootOK) {
		c.Set("Review", lvWarn)
	}
	pwText := "Password logins are disabled"
	if !pwOff {
		pwText = "Password logins are allowed" + defaultNote(s.PasswordAuth)
	}
	objs := []fyne.CanvasObject{
		titleRow("SSH server hardening", c),
		muted("Read-only security check of your sshd settings. ddalus never edits sshd_config automatically so you can't be locked out."),
	}
	if !s.ConfigReadable {
		objs = append(objs, body("Could not read /etc/ssh/sshd_config."))
	} else {
		objs = append(objs, checklist(
			checkRowWarn(pwOff, pwText),
			checkRow(kbdOff, "Keyboard-interactive logins are disabled"),
			checkRowWarn(rootOK, "Root password login is disabled"),
		))
	}
	objs = append(objs, guide("Hardening commands",
		muted("Verify key-based login works first, then create /etc/ssh/sshd_config.d/10-hardening.conf:"),
		codeBlock("PasswordAuthentication no\nKbdInteractiveAuthentication no\nPermitRootLogin no"),
		muted("Validate and reload:"),
		codeBlock("sudo sshd -t && sudo systemctl reload sshd"),
		muted("Or disable remote SSH completely: sudo systemctl disable --now sshd"),
	))
	return card(objs...)
}

func defaultNote(v string) string {
	if v == "" {
		return " (OpenSSH default)"
	}
	return ""
}

func (a *App) configureSSHAgent() {
	dialog.ShowConfirm("Use 1Password for SSH keys?",
		"ddalus will add 1Password's agent to the top of ~/.ssh/config after backing up the current file. Every host will use keys from 1Password and ask for your fingerprint.",
		func(ok bool) {
			if !ok {
				return
			}
			res, err := applySSHAgent()
			if err != nil {
				a.showError("~/.ssh/config", err)
				return
			}
			msg := "Done! Test with: ssh -T git@github.com"
			if res.Backup != "" {
				msg += "\nBackup: " + res.Backup
			}
			dialog.ShowInformation("SSH", msg, a.win)
			a.reload()
		}, a.win)
}
