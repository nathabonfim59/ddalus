package ui

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

// ShotSize is the size every screenshot is rendered at.
var ShotSize = fyne.NewSize(1100, 720)

// RenderScreenshots draws each screen headlessly with Fyne's software
// renderer and the simulated sensor, writing PNGs into dir. No window or
// display server is needed, so it runs in CI and at build time.
//
// System, Integrations and Advanced reflect the machine it runs on.
func RenderScreenshots(dir string) ([]string, error) {
	fa := test.NewApp()
	defer fa.Quit()
	win := test.NewWindow(nil)
	defer win.Close()

	a := newApp(fa, win, Options{Demo: true})
	if fake, ok := a.dev.(*fprint.FakeDevice); ok {
		fake.Step = time.Hour // never emit on its own; shots drive events
	}
	win.Resize(ShotSize)
	defer a.stopOp()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var written []string
	snap := func(name string) error {
		win.Resize(ShotSize)
		img := win.Canvas().Capture()
		p := filepath.Join(dir, name+".png")
		f, err := os.Create(p)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			return fmt.Errorf("encode %s: %w", p, err)
		}
		written = append(written, p)
		return nil
	}

	// Fingerprints page with a finger selected.
	a.show(pageFingers)
	if a.hands != nil {
		a.hands.tap(fprint.Finger{Hand: fprint.Right, Digit: fprint.Index})
	}
	if err := snap("01-fingers"); err != nil {
		return written, err
	}

	// Enrollment: in progress with a finger on the sensor, a retry, done.
	target := fprint.Finger{Hand: fprint.Left, Digit: fprint.Index}
	v := a.startEnroll(target)
	if v == nil {
		return written, fmt.Errorf("could not start simulated enrollment")
	}
	for i := 0; i < 4; i++ {
		a.onEnrollEvent(v, target, fprint.Event{Kind: fprint.EventStatus, Result: fprint.EnrollStagePassed})
	}
	a.onEnrollEvent(v, target, fprint.Event{Kind: fprint.EventFingerPresent, Present: true})
	v.fp.settle(true)
	if err := snap("02-enroll-progress"); err != nil {
		return written, err
	}
	a.onEnrollEvent(v, target, fprint.Event{Kind: fprint.EventStatus, Result: fprint.EnrollFingerNotCenter})
	v.fp.settle(false)
	if err := snap("03-enroll-retry"); err != nil {
		return written, err
	}
	for i := 0; i < 4; i++ {
		a.onEnrollEvent(v, target, fprint.Event{Kind: fprint.EventStatus, Result: fprint.EnrollStagePassed})
	}
	a.onEnrollEvent(v, target, fprint.Event{Kind: fprint.EventStatus, Result: fprint.EnrollCompleted, Done: true})
	v.fp.settle(false)
	if err := snap("04-enroll-done"); err != nil {
		return written, err
	}

	shots := []struct {
		idx  int
		name string
	}{
		{pageTest, "05-test"},
		{pageUnlock, "06-unlock"},
		{pageSSH, "07-ssh"},
		{pageAbout, "09-about"},
	}
	for _, s := range shots {
		a.show(s.idx)
		if err := snap(s.name); err != nil {
			return written, err
		}
	}
	return written, nil
}
