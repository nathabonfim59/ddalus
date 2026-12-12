package ui

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

func (a *App) fingersPage() fyne.CanvasObject {
	if a.dev == nil {
		return a.noDevicePage()
	}
	a.refreshEnrolled()
	sub := "Select a finger to add, test or remove it."
	if len(a.enrolled) == 0 {
		sub = "Select a finger to add your first fingerprint."
	}

	hands := NewHands()
	a.hands = hands
	hands.SetEnrolled(a.enrolled)

	detail := container.NewStack()
	setDetail := func(f fprint.Finger) {
		detail.Objects = []fyne.CanvasObject{a.fingerDetail(f)}
		detail.Refresh()
	}
	hands.OnSelect = setDetail

	// Auto-select a sensible default so the inspector is immediately actionable.
	initial := fprint.Finger{Hand: fprint.Right, Digit: fprint.Index}
	if len(a.enrolled) > 0 {
		initial = a.enrolled[0]
	}
	hands.Select(initial)
	setDetail(initial)

	// The legend sits right under the hands it explains, and the hands,
	// legend and detail card are centred together as one group.
	legend := container.NewCenter(container.NewHBox(
		legendItem(color.NRGBA{0xb5, 0xda, 0xff, 0xff}, colText, "Selected"),
		hSpacer(14),
		legendItem(colOK, color.NRGBA{0x8e, 0xea, 0xc0, 0xff}, "Added"),
		hSpacer(14),
		legendItem(colSurfaceHi, colControlEdge, "Not added"),
	))
	handsCol := container.NewVBox(container.NewStack(vSpacer(330), hands), legend)
	row := container.NewBorder(nil, nil, nil,
		inset(0, 0, 0, 24, fixedWidth(300, container.NewVBox(layout.NewSpacer(), detail, layout.NewSpacer()))),
		handsCol)

	return container.NewBorder(
		pageHeader("Fingerprints", sub, nil),
		nil, nil, nil,
		container.NewVBox(layout.NewSpacer(), row, layout.NewSpacer()),
	)
}

func legendItem(fill, edge color.NRGBA, text string) fyne.CanvasObject {
	dot := canvas.NewCircle(fill)
	dot.StrokeColor = edge
	dot.StrokeWidth = 1
	dotBox := container.New(layout.NewGridWrapLayout(fyne.NewSize(10, 10)), dot)
	lbl := canvas.NewText(text, colTextMuted)
	lbl.TextSize = textMeta
	return container.NewHBox(container.NewCenter(dotBox), container.NewCenter(lbl))
}

func (a *App) fingerDetail(f fprint.Finger) fyne.CanvasObject {
	enrolled := a.isEnrolled(f)
	c := newChip("Not added", lvOff)
	desc := fmt.Sprintf("Adding it takes about %d quick touches on the sensor.", a.dev.Info().EnrollStages)
	if enrolled {
		c.Set("Added", lvOK)
		desc = "Saved on this sensor. It unlocks everything turned on in Where it works."
	}

	objs := []fyne.CanvasObject{
		titleRow(f.Label(), c),
		muted(desc),
		vSpacer(4),
	}
	if enrolled {
		test := widget.NewButtonWithIcon("Test this finger", theme.ConfirmIcon(), func() { a.startVerify(&f) })
		test.Importance = widget.HighImportance

		redo := widget.NewButtonWithIcon("Scan again", theme.ViewRefreshIcon(), func() {
			dialog.ShowConfirm("Scan "+f.Label()+" again?",
				"This replaces the saved print for "+f.Label()+" with a fresh scan.",
				func(ok bool) {
					if ok {
						a.deleteThen(f, func() { a.startEnroll(f) })
					}
				}, a.win)
		})

		del := widget.NewButton("Remove", func() {
			dialog.ShowConfirm("Remove "+f.Label()+"?",
				"This finger will no longer unlock anything. You can add it again anytime.",
				func(ok bool) {
					if ok {
						a.deleteThen(f, a.reload)
					}
				}, a.win)
		})
		del.Importance = widget.LowImportance

		objs = append(objs, test, redo, del)
	} else {
		add := widget.NewButtonWithIcon("Add this finger", theme.ContentAddIcon(), func() { a.startEnroll(f) })
		add.Importance = widget.HighImportance
		objs = append(objs, add)
	}
	return card(objs...)
}

func (a *App) deleteThen(f fprint.Finger, then func()) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := a.dev.Delete(ctx, f)
		fyne.Do(func() {
			if err != nil {
				a.showError("Could not remove fingerprint", err)
				return
			}
			then()
		})
	}()
}

// ------------------------------------------------------------- enrollment

type enrollView struct {
	fp         *Fingerprint
	dots       *stepDots
	title      *canvas.Text
	hint       *canvas.Text
	sub        *widget.Label
	progress   *canvas.Text
	primary    *widget.Button
	secondary  *widget.Button
	actionsBox *fyne.Container
	actions    *fyne.Container // centers actionsBox; must re-layout when it changes
	passed     int
	stages     int
	finished   bool
}

func (a *App) startEnroll(f fprint.Finger) *enrollView {
	a.stopOp()
	info := a.dev.Info()
	v := &enrollView{
		fp:     NewFingerprint(224),
		dots:   newStepDots(info.EnrollStages),
		stages: info.EnrollStages,
	}

	v.title = canvas.NewText("Add your "+fingerName(f), colText)
	v.title.TextSize = textPageTitle
	v.title.TextStyle = fyne.TextStyle{Bold: true}
	v.title.Alignment = fyne.TextAlignCenter

	v.progress = canvas.NewText(fmt.Sprintf("Touch 0 of %d", v.stages), colTextMuted)
	v.progress.TextSize = textSmall
	v.progress.Alignment = fyne.TextAlignCenter

	v.hint = canvas.NewText(startHint(info.ScanType), colText)
	v.hint.TextSize = textLive
	v.hint.TextStyle = fyne.TextStyle{Bold: true}
	v.hint.Alignment = fyne.TextAlignCenter

	v.sub = muted("Lift and touch again each time the ridges light up. Shift your finger slightly between touches.")
	v.sub.Alignment = fyne.TextAlignCenter

	v.primary = widget.NewButton("Cancel", func() { a.show(pageFingers) })
	v.secondary = widget.NewButtonWithIcon("Test this finger", theme.ConfirmIcon(), func() { a.startVerify(&f) })

	ctx, cancel := context.WithCancel(context.Background())
	a.cancelOp = cancel
	ch, err := a.dev.Enroll(ctx, f)
	if err != nil {
		cancel()
		a.cancelOp = nil
		a.showError("Could not start scanning", err)
		return nil
	}

	v.actionsBox = container.NewHBox(fixedWidth(160, v.primary))
	v.actions = container.NewCenter(v.actionsBox)

	center := container.NewVBox(
		layout.NewSpacer(),
		v.title,
		vSpacer(6),
		container.NewCenter(v.fp),
		vSpacer(6),
		container.NewCenter(v.dots),
		v.progress,
		vSpacer(6),
		v.hint,
		container.NewCenter(fixedWidth(460, v.sub)),
		layout.NewSpacer(),
	)

	page := container.NewBorder(nil, inset(8, 0, 4, 0, v.actions), nil, nil, center)
	a.setContent(page)

	go func() {
		for e := range ch {
			e := e
			fyne.Do(func() { a.onEnrollEvent(v, f, e) })
		}
	}()
	return v
}

func startHint(scanType string) string {
	if scanType == "swipe" {
		return "Swipe your finger across the sensor"
	}
	return "Place your finger on the sensor"
}

func (a *App) onEnrollEvent(v *enrollView, f fprint.Finger, e fprint.Event) {
	if v.finished {
		return
	}
	if e.Kind == fprint.EventFingerPresent {
		v.fp.SetPresent(e.Present)
		if e.Present {
			v.setHint("Hold still…", colText)
		}
		return
	}
	switch r := e.Result; {
	case r == fprint.EnrollStagePassed:
		v.passed++
		v.fp.SetProgress(v.passed, v.stages)
		v.dots.Set(v.passed, v.stages, FPActive)
		v.setProgress()
		if float32(v.passed)/float32(v.stages) >= 0.6 {
			v.setHint("Almost there — try the edges of your finger", colText)
		} else {
			v.setHint("Nice! Lift and touch again", colText)
		}
	case r.IsRetry():
		v.fp.Retry()
		v.setHint(retryHint(r), colWarn)
	case r == fprint.EnrollCompleted:
		v.passed = v.stages
		v.dots.Set(v.passed, v.stages, FPSuccess)
		v.setProgress()
		v.finish(true, f.Label()+" added", "It unlocks everything turned on in Where it works.")
		a.cancelOp = nil
		a.refreshEnrolled()
		v.primary.SetText("Done")
		v.primary.Importance = widget.HighImportance
		v.primary.Refresh()
		v.actionsBox.Objects = []fyne.CanvasObject{
			fixedWidth(170, v.secondary),
			hSpacer(6),
			fixedWidth(160, v.primary),
		}
		v.actionsBox.Refresh()
		v.actions.Refresh()
	default:
		msg, detail := enrollFailure(r)
		v.dots.Set(v.passed, v.stages, FPError)
		v.finish(false, msg, detail)
		a.cancelOp = nil
		v.primary.SetText("Back to fingers")
		v.primary.Refresh()
	}
}

func (v *enrollView) setHint(s string, c color.Color) {
	v.hint.Text = s
	v.hint.Color = c
	v.hint.Refresh()
}

func (v *enrollView) setProgress() {
	v.progress.Text = fmt.Sprintf("Touch %d of %d", v.passed, v.stages)
	v.progress.Refresh()
}

func (v *enrollView) finish(ok bool, msg, detail string) {
	v.finished = true
	if ok {
		v.fp.Succeed()
		v.setHint(msg, colOK)
	} else {
		v.fp.Fail()
		v.setHint(msg, colError)
	}
	v.sub.SetText(detail)
}

func retryHint(r fprint.Result) string {
	switch r {
	case fprint.EnrollFingerNotCenter, fprint.VerifyFingerNotCenter:
		return "Center your finger on the sensor"
	case fprint.EnrollSwipeTooShort, fprint.VerifySwipeTooShort:
		return "That swipe was too short — try again"
	case fprint.EnrollRemoveAndRetry, fprint.VerifyRemoveAndRetry:
		return "Lift your finger completely, then try again"
	}
	return "Couldn't read that — touch again"
}

func enrollFailure(r fprint.Result) (string, string) {
	switch r {
	case fprint.EnrollDuplicate:
		return "Already added", "The sensor recognised this as a finger you already added. Each finger can only be added once."
	case fprint.EnrollDataFull:
		return "Sensor storage is full", "Remove a fingerprint you no longer need, then try again."
	case fprint.EnrollDisconnected:
		return "Sensor disconnected", "The sensor stopped responding. Try again; if it keeps happening, reboot."
	}
	return "Couldn't finish scanning", "Something went wrong while reading your finger. Try again."
}

// fingerName is the finger in running text: "left index finger", "right thumb".
func fingerName(f fprint.Finger) string {
	name := strings.ToLower(f.Label())
	if f.Digit != fprint.Thumb {
		name += " finger"
	}
	return name
}
