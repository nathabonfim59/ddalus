package ui

import (
	"image"
	"testing"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

func TestHitTestDigit(t *testing.T) {
	for _, fg := range fingerGeoms {
		got, ok := hitTestDigit(fg.tipCenter.x, fg.tipCenter.y)
		if !ok || got != fg.digit {
			t.Errorf("tip (%v, %v): got (%v, %v), want (%v, true)",
				fg.tipCenter.x, fg.tipCenter.y, got, ok, fg.digit)
		}
	}
	// Palm center and exterior should not hit any finger.
	for _, pt := range []vec2{{120, 200}, {0, 0}, {240, 20}} {
		if got, ok := hitTestDigit(pt.x, pt.y); ok {
			t.Errorf("point (%v, %v): unexpectedly hit %v", pt.x, pt.y, got)
		}
	}
}

func TestRenderHandImage(t *testing.T) {
	states := map[fprint.Digit]fingerVisual{
		fprint.Index: {selected: true, enrolled: true},
		fprint.Thumb: {enrolled: true},
		fprint.Ring:  {hovered: true},
	}
	for _, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		img := renderHandImage(260, 280, hand, states).(*image.NRGBA)
		var nonZero int
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				nonZero++
			}
		}
		if nonZero < 5000 {
			t.Errorf("%v hand rendered too few visible pixels: %d", hand, nonZero)
		}
	}
}
