// Package ui is the Fyne front end of ddalus.
package ui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

// AppID is the reverse-DNS application identifier.
const AppID = "io.github.nathabonfim59.ddalus"

// Version is set at build time with -ldflags "-X ...ui.Version=...".
var Version = "dev"

// Options configures the UI.
type Options struct {
	Demo bool // use the simulated sensor
}

// Page indices in App.pages.
const (
	pageFingers = iota
	pageTest
	pageUnlock
	pageSSH
	pageAbout
)

type page struct {
	name   string
	icon   string // name in iconPaths
	subtle bool
	build  func() fyne.CanvasObject
}

// App is the running application.
type App struct {
	fa  fyne.App
	win fyne.Window

	dev    fprint.Device
	devErr error
	demo   bool

	enrolled []fprint.Finger
	hands    *Hands // current Fingerprints page picker, if shown

	root     fyne.CanvasObject
	content  *fyne.Container
	navItems []*navItem
	pages    []page
	current  int
	cancelOp context.CancelFunc // running enroll/verify, if any
}

// Run opens the main window and blocks until it is closed.
func Run(opts Options) {
	// All off-thread UI updates go through fyne.Do; declare that so Fyne
	// enforces it instead of silently tolerating cross-thread calls.
	app.SetMetadata(fyne.AppMetadata{
		ID:         AppID,
		Name:       "ddalus",
		Version:    Version,
		Migrations: map[string]bool{"fyneDo": true},
	})
	fa := app.NewWithID(AppID)
	fa.SetIcon(appIcon)
	a := newApp(fa, fa.NewWindow("ddalus"), opts)
	a.win.Resize(fyne.NewSize(1100, 720))
	a.win.SetOnClosed(func() {
		a.stopOp()
		if a.dev != nil {
			a.dev.Close()
		}
	})
	a.win.ShowAndRun()
}

// newApp builds the UI on an existing app and window (also used by the
// headless screenshot renderer with Fyne's test driver).
func newApp(fa fyne.App, win fyne.Window, opts Options) *App {
	fa.Settings().SetTheme(ddalusTheme{})
	a := &App{fa: fa, win: win, demo: opts.Demo}
	a.openDevice()
	a.refreshEnrolled()
	a.pages = []page{
		{name: "Fingerprints", icon: "fingerprint", build: a.fingersPage},
		{name: "Test sensor", icon: "scan", build: a.testPage},
		{name: "Where it works", icon: "lock", build: a.unlockPage},
		{name: "SSH & Security", icon: "key", build: a.advancedPage},
		{name: "About ddalus", icon: "info", subtle: true, build: a.aboutPage},
	}
	a.content = container.NewStack()
	a.root = container.NewBorder(nil, nil, a.sidebar(), nil, a.content)
	// No window padding: the sidebar runs edge to edge.
	a.win.SetPadded(false)
	a.win.SetContent(a.root)
	a.show(pageFingers)
	return a
}

func (a *App) openDevice() {
	if a.demo {
		a.dev = fprint.NewFake()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	d, err := fprint.Open(ctx)
	if err != nil {
		a.devErr = err
		return
	}
	a.dev = d
}

func (a *App) refreshEnrolled() {
	if a.dev == nil {
		a.enrolled = nil
		a.updateFingerBadge()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	fs, err := a.dev.ListEnrolled(ctx)
	if err == nil {
		a.enrolled = fs
	}
	a.updateFingerBadge()
}

func (a *App) updateFingerBadge() {
	if len(a.navItems) > pageFingers {
		if a.dev != nil {
			a.navItems[pageFingers].SetBadge(fmt.Sprintf("%d of 10", len(a.enrolled)))
		} else {
			a.navItems[pageFingers].SetBadge("")
		}
	}
}

func (a *App) isEnrolled(f fprint.Finger) bool {
	for _, e := range a.enrolled {
		if e == f {
			return true
		}
	}
	return false
}

func (a *App) sidebar() fyne.CanvasObject {
	mark := newBrandMark(30)
	logo := canvas.NewText("ddalus", colText)
	logo.TextSize = 18
	logo.TextStyle = fyne.TextStyle{Bold: true}
	brand := inset(22, 12, 18, 16,
		container.NewHBox(container.NewCenter(mark), hSpacer(2), container.NewCenter(logo)),
	)

	primaryNav := container.NewVBox()
	footerNav := container.NewVBox()
	for i, p := range a.pages {
		i := i
		item := newNavItem(p.name, p.icon, func() { a.show(i) })
		item.subtle = p.subtle
		a.navItems = append(a.navItems, item)
		if p.subtle {
			footerNav.Add(item)
		} else {
			primaryNav.Add(item)
		}
	}
	a.updateFingerBadge()

	footer := container.NewVBox(
		a.sensorStatusPill(),
		vSpacer(6),
		footerNav,
	)

	bg := canvas.NewRectangle(colSidebar)
	divider := canvas.NewRectangle(colOutline)
	divider.SetMinSize(fyne.NewSize(1, 0))

	primaryNav.Layout = layout.NewCustomPaddedVBoxLayout(2)
	col := container.NewBorder(
		brand,
		inset(8, 12, 12, 12, footer),
		nil, nil,
		inset(0, 12, 0, 12, primaryNav),
	)
	rail := container.NewStack(bg, fixedWidth(220, col))
	return container.New(layout.NewCustomPaddedHBoxLayout(0), rail, divider)
}

func (a *App) sensorStatusPill() fyne.CanvasObject {
	dot := canvas.NewCircle(colOK)
	title := canvas.NewText("Sensor ready", colText)
	title.TextSize = textMeta
	sub := canvas.NewText("", colTextMuted)
	sub.TextSize = textOverline

	switch {
	case a.dev == nil:
		dot.FillColor = colError
		title.Text = "No sensor found"
		sub.Text = "Check fprintd setup"
	case a.demo:
		dot.FillColor = colWarn
		title.Text = "Demo mode"
		sub.Text = "Simulated sensor"
	default:
		dot.FillColor = colOK
		title.Text = "Sensor ready"
		info := a.dev.Info()
		name := info.Name
		if len(name) > 22 {
			name = name[:21] + "…"
		}
		sub.Text = name
	}

	// Plain status line: the dot sits on the nav icon column (centre x=19)
	// and the text on the nav label edge.
	dotBox := container.New(layout.NewGridWrapLayout(fyne.NewSize(8, 8)), dot)
	return container.NewBorder(nil, nil,
		inset(0, 10, 0, 15, container.NewCenter(dotBox)), nil,
		container.New(layout.NewCustomPaddedVBoxLayout(1), title, sub))
}

// show switches to page i, cancelling any running sensor operation.
func (a *App) show(i int) {
	a.stopOp()
	a.current = i
	for j, item := range a.navItems {
		item.SetActive(j == i)
	}
	a.setContent(a.pages[i].build())
}

func (a *App) setContent(o fyne.CanvasObject) {
	a.content.Objects = []fyne.CanvasObject{inset(26, 32, 24, 32, o)}
	a.content.Refresh()
}

func (a *App) reload() { a.show(a.current) }

func (a *App) stopOp() {
	if a.cancelOp != nil {
		a.cancelOp()
		a.cancelOp = nil
	}
}

// friendly turns errors into short sentences for dialogs.
func friendly(err error) string {
	switch {
	case errors.Is(err, fprint.ErrInUse):
		return "The sensor is busy with another program, for example sudo or a lock screen waiting for a touch. Finish that and try again."
	case errors.Is(err, fprint.ErrPermission):
		return "The system did not allow this. If an authentication dialog appeared, it was cancelled. Without a polkit agent, no dialog can appear (see Where it works)."
	case errors.Is(err, fprint.ErrBusy):
		return "Another fingerprint operation is still running."
	case errors.Is(err, fprint.ErrNoDevice):
		return "No fingerprint sensor was found."
	case errors.Is(err, fprint.ErrDaemon):
		return "fprintd, the system fingerprint service, is not available. See the setup guide to install it."
	case errors.Is(err, ErrAuthCancelled):
		return "Authentication was cancelled, so nothing was changed."
	}
	return err.Error()
}

func (a *App) showError(title string, err error) {
	dialog.ShowCustom(title, "OK", container.NewPadded(body(friendly(err))), a.win)
}
