package ui

import (
	"context"
	"fmt"
	"io"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/checks"
	"github.com/nathabonfim59/ddalus/internal/helperapi"
	"github.com/nathabonfim59/ddalus/internal/pamconf"
)

// unlockPage unifies System unlock (sudo, lock screen, polkit) and App
// integrations (1Password, Bitwarden) under a single task-oriented view:
// "Where does my fingerprint work?"
func (a *App) unlockPage() fyne.CanvasObject {
	refresh := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), a.reload)
	refresh.Importance = widget.LowImportance

	items := []fyne.CanvasObject{}

	if !checks.ModuleInstalled() {
		items = append(items, infoBanner(
			"pam_fprintd is not installed yet",
			"Install fprintd (and libpam-fprintd on Debian/Ubuntu) so Linux services can accept your fingerprint.",
		))
	}

	items = append(items, sectionLabel("System unlock"))

	if svc, ok := helperapi.Lookup("sudo"); ok {
		items = append(items, a.pamCard(svc,
			"Approve sudo commands in the terminal with your finger. Falls back to password after 10 seconds.",
		))
	}

	items = append(items, a.lockScreenCards()...)

	if svc, ok := helperapi.Lookup("polkit-1"); ok {
		items = append(items, a.polkitCard(svc))
	}

	items = append(items,
		sectionLabel("Apps"),
		a.onePasswordCard(),
		a.bitwardenCard(),
		sectionLabel("Good to know"),
		infoBanner(
			"Login screen stays password-only",
			"ddalus leaves your login screen on password so your keyring (browser passwords and app secrets) unlocks automatically at login.",
		),
		vSpacer(12),
	)

	return container.NewBorder(
		pageHeader("Where it works", "Choose what your fingerprint unlocks. Your password always works too.", refresh),
		nil, nil, nil,
		scrollPage(cards(items...)),
	)
}

// pamCard renders one PAM service with a clear header toggle and progressive
// disclosure for manual setup.
func (a *App) pamCard(svc helperapi.Service, explain string) fyne.CanvasObject {
	st := checks.PAMService(svc)
	c := newChip("Off", lvOff)
	switch {
	case !st.Installed:
		c.Set("Not installed", lvOff)
	case st.Err != nil:
		c.Set("Can't read", lvWarn)
	case st.Status.Enabled && !st.Status.FirstAuth:
		c.Set("After password", lvWarn)
	case st.Status.Enabled:
		c.Set("On", lvOK)
	}

	var actionBtn fyne.CanvasObject
	if st.Installed && st.Err == nil {
		action := helperapi.ActionEnable
		label := "Turn on"
		if st.Status.Enabled {
			action, label = helperapi.ActionDisable, "Turn off"
		}
		btn := widget.NewButton(label, func() { a.confirmPAM(svc, action) })
		if action == helperapi.ActionEnable {
			btn.Importance = widget.HighImportance
		}
		actionBtn = btn
	}

	objs := []fyne.CanvasObject{
		titleActionRow(svc.Label, c, actionBtn),
		muted(explain),
	}
	if st.Err != nil {
		objs = append(objs, body("Could not read "+st.Source+": "+st.Err.Error()))
	}
	if st.Installed && st.Err == nil {
		if st.Status.Enabled && !st.Status.FirstAuth {
			objs = append(objs, body("Fingerprint is configured after password, so you are asked for your password first. Turn it off and on again to put fingerprint first."))
		}
		etc, _ := svc.Paths()
		objs = append(objs, guide("Manual setup",
			muted("Edit "+etc+" as root (sudoedit "+etc+") and add this line above the first auth line:"),
			codeBlock(pamconf.RuleLine(pamconf.Options{Timeout: svc.Timeout})),
			muted("If "+etc+" does not exist, copy it from /usr/lib/pam.d/"+svc.Name+" first. Keep a root shell open while testing."),
		))
	}
	return card(objs...)
}

// polkitCard combines polkit PAM configuration with live polkit agent status
// so users don't have to hunt across separate cards to fix admin prompts.
func (a *App) polkitCard(svc helperapi.Service) fyne.CanvasObject {
	st := checks.PAMService(svc)
	running := checks.RunningAgent()

	c := newChip("Off", lvOff)
	switch {
	case !st.Installed:
		c.Set("Not installed", lvOff)
	case st.Err != nil:
		c.Set("Can't read", lvWarn)
	case st.Status.Enabled && running == "":
		c.Set("Needs agent", lvWarn)
	case st.Status.Enabled && !st.Status.FirstAuth:
		c.Set("After password", lvWarn)
	case st.Status.Enabled:
		c.Set("On", lvOK)
	}

	var actionBtn fyne.CanvasObject
	if st.Installed && st.Err == nil {
		action := helperapi.ActionEnable
		label := "Turn on"
		if st.Status.Enabled {
			action, label = helperapi.ActionDisable, "Turn off"
		}
		btn := widget.NewButton(label, func() { a.confirmPAM(svc, action) })
		if action == helperapi.ActionEnable {
			btn.Importance = widget.HighImportance
		}
		actionBtn = btn
	}

	objs := []fyne.CanvasObject{
		titleActionRow(svc.Label, c, actionBtn),
		muted("Approve system dialogs (mounting drives, pkexec, settings) and 1Password system unlock with your fingerprint."),
	}

	if running != "" {
		objs = append(objs, checkRow(true, fmt.Sprintf("Authentication dialog agent is running (%s)", running)))
	} else {
		objs = append(objs, checkRowWarn(false, "No authentication dialog agent is running — tiling compositors (niri, sway, Hyprland) need one to show prompts."))
		agentBtn := widget.NewButton("Set up agent for me", func() {
			name, err := setupPolkitAgent()
			if err != nil {
				a.showError("Polkit agent", err)
				return
			}
			dialog.ShowInformation("Polkit agent", name+" is now running and will start automatically at login.", a.win)
			a.reload()
		})
		agentBtn.Importance = widget.HighImportance
		objs = append(objs, container.NewHBox(agentBtn))
	}

	etc, _ := svc.Paths()
	objs = append(objs, guide("Manual setup",
		muted("PAM rule for "+etc+":"),
		codeBlock(pamconf.RuleLine(pamconf.Options{Timeout: svc.Timeout})),
		muted("If your compositor doesn't include a polkit agent, install mate-polkit and start it with your session:"),
		codeBlock("sudo pacman -S mate-polkit      # Arch\nsudo apt install mate-polkit    # Debian/Ubuntu\nsudo dnf install mate-polkit    # Fedora"),
		muted("For niri (config.kdl):"),
		codeBlock(`spawn-at-startup "/usr/lib/mate-polkit/polkit-mate-authentication-agent-1"`),
	))
	return card(objs...)
}

// confirmPAM shows the exact diff, then runs the helper through pkexec.
func (a *App) confirmPAM(svc helperapi.Service, action helperapi.Action) {
	st := checks.PAMService(svc)
	data, err := readFileLimited(st.Source)
	if err != nil {
		a.showError("Could not read "+svc.Name, err)
		return
	}
	var next []byte
	if action == helperapi.ActionEnable {
		next, _, err = pamconf.Enable(data, pamconf.Options{Timeout: svc.Timeout})
	} else {
		next, _, err = pamconf.Disable(data)
	}
	if err != nil {
		a.showError("Can't change "+svc.Name+" automatically", err)
		return
	}
	etc, _ := svc.Paths()
	diff := widget.NewMultiLineEntry()
	diff.SetText(pamconf.Diff(data, next))
	diff.TextStyle = fyne.TextStyle{Monospace: true}
	diff.Wrapping = fyne.TextWrapOff
	diff.SetMinRowsVisible(minInt(countLines(diff.Text), 12))
	content := container.NewVBox(
		body("ddalus will apply this change to "+etc+" after backing up the current file to "+helperapi.BackupDir+". Your system will ask for your password."),
		diff)
	d := dialog.NewCustomConfirm("Update "+svc.Label+"?", "Apply change", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		go func() {
			resp, err := runHelper(context.Background(), action, svc.Name)
			fyne.Do(func() {
				if err != nil {
					a.showError("Nothing was changed", err)
					return
				}
				msg := "Updated successfully."
				if resp.Backup != "" {
					msg += " Backup saved to: " + resp.Backup
				}
				if resp.Removed {
					msg += " The system's original file applies again."
				}
				dialog.ShowInformation(svc.Label, msg, a.win)
				a.reload()
			})
		}()
	}, a.win)
	d.Resize(fyne.NewSize(640, 420))
	d.Show()
}

func readFileLimited(p string) ([]byte, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf, err := io.ReadAll(io.LimitReader(f, pamconf.MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(buf) > pamconf.MaxSize {
		return nil, pamconf.ErrTooLarge
	}
	return buf, nil
}

func (a *App) lockScreenCards() []fyne.CanvasObject {
	var out []fyne.CanvasObject
	if handled, note := checks.DesktopHandlesFingerprint(); handled {
		out = append(out, card(titleRow("Lock screen", newChip("Managed by desktop", lvInfo)),
			muted(note+" Add a finger and your desktop lock screen will offer it automatically.")))
	}
	found := false
	for _, l := range checks.Lockers() {
		if !l.Installed {
			continue
		}
		found = true
		if l.PAM != "" {
			if svc, ok := helperapi.Lookup(l.PAM); ok {
				out = append(out, a.pamCard(svc, "Unlock "+l.Name+" with your fingerprint. "+lockerTip(l.Name)))
			}
			continue
		}
		out = append(out, card(titleRow(l.Name, newChip("Manual config", lvInfo)),
			muted(l.Name+" configures fingerprint support in its own config file:"),
			codeBlock(l.Note)))
	}
	if !found && len(out) == 0 {
		out = append(out, card(titleRow("Lock screen", newChip("None detected", lvOff)),
			muted("No supported standalone screen locker was found (swaylock, gtklock, waylock, i3lock, hyprlock).")))
	}
	return out
}

func lockerTip(name string) string {
	if name == "swaylock" {
		return "Press Enter on the empty password field, then touch the sensor."
	}
	return ""
}
