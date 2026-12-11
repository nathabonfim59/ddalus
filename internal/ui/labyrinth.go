package ui

import (
	_ "embed"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// The ddalus mark: a closed arch (the labyrinth wall, with an entrance in
// the floor), concentric inner arches (fingerprint ridges) and a stem that
// walks in through the entrance to the centre.
//
// Geometry matches design/logo/logo.py on a 256-unit grid: the outer
// radius is rings × pitch, so every gap (stem to arch, arch to floor,
// entrance, and the breaks cut into ridges) has the same width. rings = 2
// with no breaks is the logo itself.

//go:embed appicon.svg
var appIconSVG []byte

// appIcon is the window/taskbar icon; packaging/icons ships the same file.
var appIcon = fyne.NewStaticResource("io.github.nathabonfim59.ddalus.svg", appIconSVG)

// labSeg is one stroke of the mark: a straight bar, or an arc around
// (cx,cy) from angle a0 to a1 (degrees, 0 = top, clockwise). Bars light
// from (x1,y1) towards (x2,y2), arcs from a0 towards a1. Bars always have
// round ends; an arc gets a round cap only where a break cut it
// (capStart/capEnd), its other ends meet a bar that covers them.
type labSeg struct {
	arc              bool
	x1, y1, x2, y2   float32
	cx, cy, r        float32
	a0, a1           float32
	capStart, capEnd bool
	unit             int // lighting step this stroke belongs to
}

func (s labSeg) length() float32 {
	if s.arc {
		return s.r * float32(math.Abs(float64(s.a1-s.a0))) * math.Pi / 180
	}
	return float32(math.Hypot(float64(s.x2-s.x1), float64(s.y2-s.y1)))
}

// sub is the part of s between fractions t0 and t1 of its length.
func (s labSeg) sub(t0, t1 float32) labSeg {
	if s.arc {
		a := s.a0 + (s.a1-s.a0)*t0
		b := s.a0 + (s.a1-s.a0)*t1
		s.capStart = s.capStart || t0 > 0
		s.capEnd = s.capEnd || t1 < 1
		s.a0, s.a1 = a, b
		return s
	}
	dx, dy := s.x2-s.x1, s.y2-s.y1
	s.x1, s.y1, s.x2, s.y2 = s.x1+dx*t0, s.y1+dy*t0, s.x1+dx*t1, s.y1+dy*t1
	return s
}

// cutPath breaks a path at the given fractions of its length, leaving a
// visible gap of width gap at each (the stroke's round caps add w). Each
// resulting piece (a continuous stroke) gets its own unit, from firstUnit.
func cutPath(path []labSeg, cuts []float32, gap, w float32, firstUnit int) []labSeg {
	var total float32
	for _, s := range path {
		total += s.length()
	}
	half := (gap + w) / 2
	// Kept intervals of path distance.
	var keep [][2]float32
	from := float32(0)
	for _, c := range cuts {
		keep = append(keep, [2]float32{from, c*total - half})
		from = c*total + half
	}
	keep = append(keep, [2]float32{from, total})

	var out []labSeg
	start := float32(0)
	for _, s := range path {
		l := s.length()
		for ki, k := range keep {
			a, b := maxf(k[0], start), minf(k[1], start+l)
			if b-a > 0.01 {
				piece := s.sub((a-start)/l, (b-start)/l)
				piece.unit = firstUnit + ki
				out = append(out, piece)
			}
		}
		start += l
	}
	return out
}

type labyrinthGeom struct {
	w     float32 // stroke width in grid units
	segs  []labSeg
	units int // lighting steps: each stroke of the outer wall, each piece of an inner ridge, the stem
}

// newLabyrinthGeom lays out the mark with the given number of arches.
// breaks[k] lists where inner arch k (1 = outermost inner arch) is broken,
// as fractions of its length from the left leg's foot. Segments are ordered
// as the path is walked: the outer wall from the entrance round to the
// other side, each inner arch, then the stem.
func newLabyrinthGeom(rings int, breaks map[int][]float32) labyrinthGeom {
	n := float32(rings)
	// Keep the logo's stroke:gap ratio (28:20) whatever the ring count:
	// w + gap = pitch = R/n and R = 110 - w/2 (18-unit margin).
	w := 3080 / (48*n + 14)
	R := 110 - w/2
	p := R / n
	cy := 18 + w/2 + R
	yb := 238 - w/2

	bar := func(x1, y1, x2, y2 float32) labSeg { return labSeg{x1: x1, y1: y1, x2: x2, y2: y2} }
	arc := func(r float32) labSeg { return labSeg{arc: true, cx: 128, cy: cy, r: r, a0: -90, a1: 90} }
	g := labyrinthGeom{w: w}
	add := func(s labSeg) { s.unit = g.units; g.units++; g.segs = append(g.segs, s) }
	// The outer wall is one stroke, traced a side at a time.
	for _, s := range []labSeg{bar(128-p, yb, 128-R, yb), bar(128-R, yb, 128-R, cy), arc(R),
		bar(128+R, cy, 128+R, yb), bar(128+R, yb, 128+p, yb)} {
		add(s)
	}
	for k := 1; k < rings; k++ {
		r := R - float32(k)*p
		path := []labSeg{bar(128-r, yb-p, 128-r, cy), arc(r), bar(128+r, cy, 128+r, yb-p)}
		g.segs = append(g.segs, cutPath(path, breaks[k], p-w, w, g.units)...)
		g.units += len(breaks[k]) + 1
	}
	add(bar(128, yb, 128, cy)) // the stem, walking in
	return g
}

// segDraw is the canvas objects for one segment: the stroke, plus round
// caps used by arcs (at a break, or as the moving head while lighting).
type segDraw struct {
	main       fyne.CanvasObject
	head, tail *canvas.Circle
}

// labyrinthDraw holds the canvas objects for one mark: a base layer and,
// on top, a lit layer that can be partly filled per segment.
type labyrinthDraw struct {
	g         labyrinthGeom
	base, lit []segDraw
}

func newLabyrinthDraw(g labyrinthGeom) *labyrinthDraw {
	l := &labyrinthDraw{g: g}
	mk := func(s labSeg) segDraw {
		if s.arc {
			return segDraw{
				main: canvas.NewArc(s.a0, s.a1, 0.5, color.Transparent),
				head: canvas.NewCircle(color.Transparent),
				tail: canvas.NewCircle(color.Transparent),
			}
		}
		return segDraw{main: canvas.NewRectangle(color.Transparent)}
	}
	for _, s := range g.segs {
		l.base = append(l.base, mk(s))
		l.lit = append(l.lit, mk(s))
	}
	return l
}

func (l *labyrinthDraw) objects() []fyne.CanvasObject {
	var o []fyne.CanvasObject
	for _, layer := range [][]segDraw{l.base, l.lit} {
		for _, d := range layer {
			o = append(o, d.main)
			if d.head != nil {
				o = append(o, d.tail, d.head)
			}
		}
	}
	return o
}

// layout draws the mark in the d×d square at o. fill[u] is how much of
// lighting unit u is lit (nil: no lit layer), traced along its strokes;
// baseCol gives each unit's unlit colour.
func (l *labyrinthDraw) layout(o fyne.Position, d float32, fill []float32, baseCol func(unit int) color.Color, litCol color.Color) {
	total := make([]float32, l.g.units)
	for _, s := range l.g.segs {
		total[s.unit] += s.length()
	}
	before := make([]float32, l.g.units) // unit length already walked
	for i, s := range l.g.segs {
		place(l.base[i], s, l.g.w, o, d, 1, baseCol(s.unit))
		f := float32(0)
		if fill != nil {
			f = clamp01((fill[s.unit]*total[s.unit] - before[s.unit]) / s.length())
		}
		before[s.unit] += s.length()
		place(l.lit[i], s, l.g.w, o, d, f, litCol)
	}
}

func solid(c color.Color) func(int) color.Color { return func(int) color.Color { return c } }

// place sizes one segment drawn to fraction f. Bars are rounded rectangles
// that overrun their end points by half a stroke: that gives round caps at
// free ends and round joins at corners, and hides the square ends of arcs.
func place(sd segDraw, s labSeg, wu float32, o fyne.Position, d, f float32, c color.Color) {
	k := d / 256
	w := wu * k
	hidden := f <= 0.001
	switch v := sd.main.(type) {
	case *canvas.Arc:
		ro := (s.r + wu/2) * k
		end := s.a0 + (s.a1-s.a0)*f
		v.CutoutRatio = (s.r - wu/2) / (s.r + wu/2)
		v.StartAngle, v.EndAngle = s.a0, end
		v.FillColor = c
		v.Hidden = hidden
		v.Resize(fyne.NewSize(2*ro, 2*ro))
		v.Move(fyne.NewPos(o.X+s.cx*k-ro, o.Y+s.cy*k-ro))
		v.Refresh()
		cap := func(ci *canvas.Circle, angle float32, show bool) {
			rad := float64(angle) * math.Pi / 180
			x := o.X + (s.cx+s.r*float32(math.Sin(rad)))*k
			y := o.Y + (s.cy-s.r*float32(math.Cos(rad)))*k
			ci.FillColor = c
			ci.Hidden = !show
			ci.Resize(fyne.NewSize(w, w))
			ci.Move(fyne.NewPos(x-w/2, y-w/2))
			ci.Refresh()
		}
		cap(sd.tail, s.a0, !hidden && s.capStart)
		cap(sd.head, end, !hidden && (f < 1 || s.capEnd))
	case *canvas.Rectangle:
		ex, ey := s.x1+(s.x2-s.x1)*f, s.y1+(s.y2-s.y1)*f
		x0, x1 := minf(s.x1, ex)*k-w/2, maxf(s.x1, ex)*k+w/2
		y0, y1 := minf(s.y1, ey)*k-w/2, maxf(s.y1, ey)*k+w/2
		v.FillColor = c
		v.CornerRadius = w / 2
		v.Hidden = hidden
		v.Resize(fyne.NewSize(x1-x0, y1-y0))
		v.Move(fyne.NewPos(o.X+x0, o.Y+y0))
		v.Refresh()
	}
}

// mix blends a towards b by t (0..1).
func mix(a, b color.NRGBA, t float32) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}
