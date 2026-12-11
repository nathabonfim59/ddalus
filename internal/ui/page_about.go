package ui

import (
	"net/url"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/sshconf"
)

func (a *App) aboutPage() fyne.CanvasObject {
	repo, _ := url.Parse("https://github.com/nathabonfim59/ddalus")

	title := canvas.NewText("ddalus", colText)
	title.TextSize = textPageTitle
	title.TextStyle = fyne.TextStyle{Bold: true}
	verText := Version
	if len(verText) > 0 && verText[0] >= '0' && verText[0] <= '9' {
		verText = "v" + verText
	}
	ver := canvas.NewText("Version "+verText, colTextMuted)
	ver.TextSize = textMeta

	hero := container.NewBorder(
		nil, nil,
		container.NewHBox(container.NewCenter(newBrandMark(52)), hSpacer(6)),
		nil,
		container.NewVBox(title, flush(muted("Fingerprint manager for any Linux desktop")), ver),
	)

	link := widget.NewHyperlink("github.com/nathabonfim59/ddalus", repo)
	return scrollPage(container.NewVBox(
		hero,
		vSpacer(18),
		sectionTitle("After Daedalus, builder of the labyrinth"),
		flush(muted("A fingerprint is a little labyrinth of ridges. ddalus helps you add yours and choose where it unlocks, on GNOME, KDE, niri, sway, Hyprland, COSMIC and more.")),
		sectionLabel("How it stays safe"),
		checklist(
			bulletRow("Talks directly to fprintd over D-Bus. No vendor blobs."),
			bulletRow("Never runs as root. System edits go through a small, verified helper."),
			bulletRow("Shows the exact change and backs up every file before making it."),
		),
		vSpacer(8),
		inset(0, 0, 0, -theme.InnerPadding(), link),
	))
}

func applySSHAgent() (sshconf.Result, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return sshconf.Result{}, err
	}
	return sshconf.Apply(filepath.Join(home, ".ssh", "config"))
}
