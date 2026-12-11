package ui

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

func (a *App) testPage() fyne.CanvasObject {
	if a.dev == nil {
		return a.noDevicePage()
	}
	a.refreshEnrolled()
	if len(a.enrolled) == 0 {
		goBtn := widget.NewButtonWithIcon("Add a fingerprint", theme.ContentAddIcon(), func() { a.show(pageFingers) })
		goBtn.Importance = widget.HighImportance
		return container.NewVBox(
			pageHeader("Test sensor", "Check that the sensor recognises your fingers.", nil),
			maxWidth(560, card(
				sectionTitle("No fingerprints added yet"),
				muted("Add at least one finger first, then come back here to test how well your sensor reads it."),
				vSpacer(4),
				container.NewHBox(goBtn),
			)),
		)
	}
	return a.verifyView(nil, false)
}

// startVerify opens the test page focused on one finger and starts at once.
func (a *App) startVerify(f *fprint.Finger) {
	a.stopOp()
	a.current = pageTest
	for j, item := range a.navItems {
		item.SetActive(j == pageTest)
	}
	a.setContent(a.verifyView(f, true))
}

func (a *App) verifyView(target *fprint.Finger, autostart bool) fyne.CanvasObject {
	opts := []string{"Any added finger"}
	for _, f := range a.enrolled {
		opts = append(opts, f.Label())
	}
	pick := widget.NewSelect(opts, nil)
	pick.SetSelectedIndex(0)
	if target != nil {
		for i, f := range a.enrolled {
			if f == *target {
				pick.SetSelectedIndex(i + 1)
			}
		}
	}

	fp := NewFingerprint(220)
	hint := canvas.NewText("Ready to test", colText)
	hint.TextSize = textLive
	hint.TextStyle = fyne.TextStyle{Bold: true}
	hint.Alignment = fyne.TextAlignCenter

	tip := muted("Choose a finger, press Start test, then touch the sensor.")
	tip.Alignment = fyne.TextAlignCenter

	var start *widget.Button
	start = widget.NewButton("Start test", func() {
		var f *fprint.Finger
		if i := pick.SelectedIndex(); i > 0 && i <= len(a.enrolled) {
			sel := a.enrolled[i-1]
			f = &sel
		}
		a.stopOp()
		fp.Reset()
		hint.Text, hint.Color = "Touch the sensor now…", colText
		hint.Refresh()
		if f != nil {
			tip.SetText("Testing " + f.Label() + " specifically.")
		} else {
			tip.SetText("Testing against any of your added fingers.")
		}
		ctx, cancel := context.WithCancel(context.Background())
		a.cancelOp = cancel
		ch, err := a.dev.Verify(ctx, f)
		if err != nil {
			cancel()
			a.cancelOp = nil
			a.showError("Could not start the test", err)
			return
		}
		start.Disable()
		go func() {
			for e := range ch {
				e := e
				fyne.Do(func() {
					switch {
					case e.Kind == fprint.EventFingerPresent:
						fp.SetPresent(e.Present)
					case e.Result == fprint.VerifyMatch:
						fp.Succeed()
						hint.Text, hint.Color = "Recognised!", colOK
						tip.SetText("Your sensor read this fingerprint clearly.")
					case e.Result == fprint.VerifyNoMatch:
						fp.Fail()
						hint.Text, hint.Color = "Not recognised", colError
						tip.SetText("Try adjusting your finger or scanning it again if this happens often.")
					case e.Result.IsRetry():
						fp.Shake()
						hint.Text, hint.Color = retryHint(e.Result), colWarn
					case e.Done:
						fp.Fail()
						hint.Text, hint.Color = "Sensor stopped responding", colError
					}
					hint.Refresh()
				})
			}
			fyne.Do(func() {
				start.SetText("Test again")
				start.Enable()
			})
		}()
	})
	start.Importance = widget.HighImportance
	if autostart {
		defer start.OnTapped()
	}

	controls := container.NewCenter(container.NewHBox(
		container.New(layout.NewGridWrapLayout(fyne.NewSize(230, 40)), pick),
		hSpacer(6),
		container.New(layout.NewGridWrapLayout(fyne.NewSize(140, 40)), start),
	))

	center := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(fp),
		vSpacer(8),
		hint,
		container.NewCenter(fixedWidth(440, tip)),
		vSpacer(10),
		controls,
		layout.NewSpacer(),
	)

	return container.NewBorder(
		pageHeader("Test sensor", "Check that the sensor recognises your fingers.", nil),
		nil, nil, nil,
		center,
	)
}

func (a *App) noDevicePage() fyne.CanvasObject {
	msg := "No fingerprint sensor is available."
	if a.devErr != nil {
		msg = friendly(a.devErr)
	}
	retry := widget.NewButtonWithIcon("Try again", theme.ViewRefreshIcon(), func() { a.openDevice(); a.reload() })
	retry.Importance = widget.HighImportance
	return container.NewVBox(
		pageHeader("Fingerprints", "Connect a fingerprint sensor to get started.", nil),
		maxWidth(740, card(
			titleRow("Sensor not available", newChip("Unavailable", lvWarn)),
			body(msg),
			vSpacer(4),
			container.NewHBox(retry),
			vSpacer(4),
			guide("How to install the fingerprint service (fprintd)",
				muted("ddalus uses fprintd, the standard Linux fingerprint service. Install it with your package manager:"),
				codeBlock("# Arch Linux\nsudo pacman -Syu fprintd\n\n# Debian / Ubuntu\nsudo apt install fprintd libpam-fprintd\n\n# Fedora\nsudo dnf install fprintd fprintd-pam"),
				muted("On Arch, upgrade the system together with it (-Syu) so shared libraries stay in sync."),
				muted("Then check that your sensor is detected with: fprintd-list $USER"),
			),
		)),
	)
}
