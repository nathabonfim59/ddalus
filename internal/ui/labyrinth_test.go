package ui

import (
	"bytes"
	"math"
	"os"
	"testing"
)

// The window icon and the packaged icon must be the same picture.
func TestAppIconMatchesPackaging(t *testing.T) {
	pkg, err := os.ReadFile("../../packaging/icons/io.github.nathabonfim59.ddalus.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pkg, appIconSVG) {
		t.Fatal("internal/ui/appicon.svg differs from packaging/icons/io.github.nathabonfim59.ddalus.svg; copy one over the other")
	}
}

// Every gap in the mark is pitch - stroke, for any ring count: stem to
// innermost arch, inner leg ends to the floor, entrance edges to the stem.
func TestLabyrinthGapsEqual(t *testing.T) {
	for _, rings := range []int{2, 3, 4} {
		g := newLabyrinthGeom(rings, nil)
		outer := g.segs[2] // outer arc
		p := outer.r / float32(rings)
		want := p - g.w
		if rings == 2 && math.Abs(float64(g.w-28)) > 1e-3 {
			t.Errorf("rings=2 must be the logo (stroke 28), got %v", g.w)
		}
		stem := g.segs[len(g.segs)-1]
		inner := g.segs[len(g.segs)-3] // innermost arc
		floor := g.segs[0]

		leg := g.segs[5] // first inner arch, left leg; y1 is its free end
		gaps := map[string]float32{
			"stem top to innermost arch": (stem.y2 - g.w/2) - (inner.cy - inner.r + g.w/2),
			"stem to innermost leg":      inner.r - g.w, // stem on the arch's centre line
			"entrance edge to stem":      stem.x1 - floor.x1 - g.w,
			"leg end to floor":           (floor.y1 - g.w/2) - (leg.y1 + g.w/2),
		}
		for name, got := range gaps {
			if math.Abs(float64(got-want)) > 1e-3 {
				t.Errorf("rings=%d %s: gap %v, want %v", rings, name, got, want)
			}
		}
	}
}

// A break in a ridge leaves the same visible gap as the space between
// ridges, and each piece is one lighting unit.
func TestLabyrinthBreaks(t *testing.T) {
	g := enrollGeom
	p := g.segs[2].r / 3
	want := p - g.w
	end := func(s labSeg, atEnd bool) (float64, float64) {
		if !s.arc {
			if atEnd {
				return float64(s.x2), float64(s.y2)
			}
			return float64(s.x1), float64(s.y1)
		}
		a := s.a0
		if atEnd {
			a = s.a1
		}
		rad := float64(a) * math.Pi / 180
		return float64(s.cx) + float64(s.r)*math.Sin(rad), float64(s.cy) - float64(s.r)*math.Cos(rad)
	}
	breaks := 0
	for i := 1; i < len(g.segs); i++ {
		a, b := g.segs[i-1], g.segs[i]
		if a.unit == b.unit || i < 5 || i == len(g.segs)-1 {
			continue // same piece, the outer wall, or the stem
		}
		ax, ay := end(a, true)
		bx, by := end(b, false)
		if math.Hypot(bx-ax, by-ay) > 2*float64(p) { // jump to the next ridge, not a break
			continue
		}
		breaks++
		// Endpoints are on the same circle, so compare along the chord.
		got := math.Hypot(bx-ax, by-ay) - float64(g.w)
		if math.Abs(got-float64(want)) > 1.5 { // chord vs arc length on a curve
			t.Errorf("break before seg %d: visible gap %.2f, want %.2f", i, got, want)
		}
	}
	if breaks != 3 {
		t.Errorf("found %d breaks, want 3", breaks)
	}
	if g.units != 5+3+2+1 {
		t.Errorf("units = %d, want 11", g.units)
	}
}
