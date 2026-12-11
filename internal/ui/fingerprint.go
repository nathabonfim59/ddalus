package ui

import (
	"image/color"
	"math"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ridge is one arc segment of the stylised fingerprint, in degrees
// (0 = top, clockwise) on ring index ring.
type ridge struct {
	ring       int
	start, end float32
}

// The glyph: concentric rings broken into segments, open towards the
// bottom like a fingerprint's core loop. Ordered inner > outer, which is
// also the order in which enrollment lights them.
var ridges = []ridge{
	{0, -150, 150},
	{1, -160, 40}, {1, 70, 160},
	{2, -170, -20}, {2, 10, 165},
	{3, -175, 100}, {3, 125, 175},
	{4, -140, 172},
	{5, -176, -60}, {5, -35, 120},
	{6, -125, 150},
	{7, -100, 95},
}

const rings = 8

// labyrinthGlyph draws enrollment as the ddalus mark: each accepted touch
// traces the next stretch of the labyrinth, and the last one walks the stem
// in to the centre. DDALUS_GLYPH=rings brings back the concentric rings.
var labyrinthGlyph = os.Getenv("DDALUS_GLYPH") != "rings"

// enrollGeom is the mark with one more arch than the logo, and the inner
// ridges broken the way real ridges end and restart, so a typical 8–15
// stage enrollment has a piece to light per touch.
var enrollGeom = newLabyrinthGeom(3, map[int][]float32{1: {0.30, 0.78}, 2: {0.62}})

// partCount is how many separately lit strokes the glyph has.
func partCount() int {
	if labyrinthGlyph {
		return enrollGeom.units
	}
	return len(ridges)
}

// FingerprintState is what the graphic is currently showing.
type FingerprintState int

const (
	FPIdle FingerprintState = iota
	FPActive
	FPSuccess
	FPError
)

// Fingerprint is an animated fingerprint glyph that fills as enrollment
// progresses.
type Fingerprint struct {
	widget.BaseWidget

	fill      []float32 // 0..1 lit fraction per ridge
	target    int       // ridges that should end up lit
	shake     float32   // horizontal offset in px
	pulse     float32   // 0..1 presence glow
	badge     float32   // 0..1 completion badge scale
	flash     float32   // 0..1 retry highlight on the pieces still to read
	done      int       // stages passed, and of how many
	total     int
	retried   bool // the last event was a retry (kept for screenshots)
	state     FingerprintState
	glyphSize float32

	fillAnim, shakeAnim, pulseAnim, badgeAnim, flashAnim *fyne.Animation
}

// NewFingerprint creates a glyph of the given diameter.
func NewFingerprint(size float32) *Fingerprint {
	f := &Fingerprint{fill: make([]float32, partCount()), glyphSize: size}
	f.ExtendBaseWidget(f)
	return f
}

// Reset clears progress.
func (f *Fingerprint) Reset() {
	f.stopAll()
	for i := range f.fill {
		f.fill[i] = 0
	}
	f.target, f.shake, f.pulse, f.badge, f.flash = 0, 0, 0, 0, 0
	f.done, f.total, f.retried = 0, 0, false
	f.state = FPIdle
	f.Refresh()
}

func (f *Fingerprint) stopAll() {
	for _, a := range []*fyne.Animation{f.fillAnim, f.shakeAnim, f.pulseAnim, f.badgeAnim, f.flashAnim} {
		if a != nil {
			a.Stop()
		}
	}
}

// SetProgress animates the glyph to show done out of total stages.
func (f *Fingerprint) SetProgress(done, total int) {
	if total < 1 {
		total = 1
	}
	if done < 0 {
		done = 0
	}
	if done > total {
		done = total
	}
	f.state = FPActive
	f.done, f.total, f.retried = done, total, false
	f.flash = 0
	f.animateTo(stageTarget(done, total), 450*time.Millisecond)
}

// stageTarget is how many pieces are lit after done of total stages.
func stageTarget(done, total int) int {
	t := int(math.Round(float64(done) * float64(partCount()) / float64(total)))
	if done > 0 && t == 0 {
		t = 1
	}
	return t
}

// pending is the range of pieces the next good touch will light.
func (f *Fingerprint) pending() (from, to int) {
	if f.total == 0 {
		return 0, 0
	}
	return stageTarget(f.done, f.total), stageTarget(min(f.done+1, f.total), f.total)
}

// Retry shakes the glyph and flashes the pieces the failed touch should
// have lit, in the retry colour. fprintd says why a touch failed, not
// which part of the finger it missed, so this shows what is still to read.
func (f *Fingerprint) Retry() {
	f.Shake()
	if !labyrinthGlyph {
		return
	}
	f.retried = true
	if f.flashAnim != nil {
		f.flashAnim.Stop()
	}
	f.flashAnim = fyne.NewAnimation(900*time.Millisecond, func(p float32) {
		// Two soft pulses, then settle back to dim.
		f.flash = float32(math.Abs(math.Sin(float64(p) * 2 * math.Pi)))
		f.Refresh()
	})
	f.flashAnim.Curve = fyne.AnimationLinear
	f.flashAnim.Start()
}

// FillAll lights every ridge (used for "already enrolled" and success).
func (f *Fingerprint) FillAll(d time.Duration) { f.animateTo(partCount(), d) }

func (f *Fingerprint) animateTo(target int, d time.Duration) {
	if f.fillAnim != nil {
		f.fillAnim.Stop()
	}
	from := make([]float32, len(f.fill))
	copy(from, f.fill)
	f.target = target
	// Sweep the newly lit ridges one after another within d.
	first := 0
	for first < len(from) && from[first] >= 1 {
		first++
	}
	span := target - first
	f.fillAnim = fyne.NewAnimation(d, func(p float32) {
		for i := range f.fill {
			switch {
			case i < first:
				f.fill[i] = 1
			case i >= target:
				// Ridges beyond the target fade back (e.g. after Reset).
				f.fill[i] = from[i] * (1 - p)
			default:
				if span <= 0 {
					f.fill[i] = 1
					continue
				}
				// Each ridge gets an overlapping slice of the timeline.
				k := float32(i-first) / float32(span)
				w := 1.6 / float32(span)
				local := (p - k*(1-w)) / w
				f.fill[i] = clamp01(maxf(from[i], local))
			}
		}
		f.Refresh()
	})
	f.fillAnim.Curve = fyne.AnimationEaseOut
	f.fillAnim.Start()
}

// settle stops every animation and jumps to its end state. Used by the
// headless screenshot renderer, where animations do not tick.
func (f *Fingerprint) settle(present bool) {
	f.stopAll()
	for i := range f.fill {
		if i < f.target {
			f.fill[i] = 1
		} else {
			f.fill[i] = 0
		}
	}
	f.shake = 0
	f.pulse = 0
	f.flash = 0
	if f.retried {
		f.flash = 1 // a still frame shows the retry at its peak
	}
	if present {
		f.pulse = 1
	}
	if f.state == FPSuccess || f.state == FPError {
		f.badge = 1
	}
	f.Refresh()
}

// Shake plays a short decaying horizontal shake (bad read).
func (f *Fingerprint) Shake() {
	if f.shakeAnim != nil {
		f.shakeAnim.Stop()
	}
	f.shakeAnim = fyne.NewAnimation(420*time.Millisecond, func(p float32) {
		f.shake = float32(math.Sin(float64(p)*math.Pi*6)) * 10 * (1 - p)
		f.Refresh()
	})
	f.shakeAnim.Curve = fyne.AnimationLinear
	f.shakeAnim.Start()
}

// SetPresent shows or hides the glow while a finger is on the sensor.
func (f *Fingerprint) SetPresent(present bool) {
	if f.pulseAnim != nil {
		f.pulseAnim.Stop()
		f.pulseAnim = nil
	}
	if !present {
		start := f.pulse
		f.pulseAnim = fyne.NewAnimation(250*time.Millisecond, func(p float32) {
			f.pulse = start * (1 - p)
			f.Refresh()
		})
		f.pulseAnim.Start()
		return
	}
	f.pulseAnim = fyne.NewAnimation(900*time.Millisecond, func(p float32) {
		f.pulse = 0.55 + 0.45*p
		f.Refresh()
	})
	f.pulseAnim.AutoReverse = true
	f.pulseAnim.RepeatCount = fyne.AnimationRepeatForever
	f.pulseAnim.Start()
}

// Succeed fills the glyph and pops in the check badge.
func (f *Fingerprint) Succeed() {
	f.state = FPSuccess
	f.SetPresent(false)
	f.FillAll(350 * time.Millisecond)
	f.popBadge()
}

// Fail tints the glyph red and shakes it.
func (f *Fingerprint) Fail() {
	f.state = FPError
	f.SetPresent(false)
	f.Shake()
	f.popBadge()
}

func (f *Fingerprint) popBadge() {
	if f.badgeAnim != nil {
		f.badgeAnim.Stop()
	}
	f.badgeAnim = fyne.NewAnimation(420*time.Millisecond, func(p float32) {
		f.badge = backOut(p)
		f.Refresh()
	})
	f.badgeAnim.Curve = fyne.AnimationLinear
	f.badgeAnim.Start()
}

// backOut overshoots slightly before settling — the "pop" feel.
func backOut(t float32) float32 {
	const s = 1.70158
	t--
	return t*t*((s+1)*t+s) + 1
}

func clamp01(x float32) float32 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (f *Fingerprint) MinSize() fyne.Size {
	return fyne.NewSize(f.glyphSize+40, f.glyphSize+40)
}

func (f *Fingerprint) CreateRenderer() fyne.WidgetRenderer {
	r := &fpRenderer{f: f}
	r.glow = canvas.NewCircle(color.Transparent)
	r.halo = canvas.NewCircle(color.Transparent)
	r.badgeBG = canvas.NewCircle(colOK)
	r.badgeIcon = canvas.NewImageFromResource(theme.NewInvertedThemedResource(theme.ConfirmIcon()))
	r.badgeIcon.FillMode = canvas.ImageFillContain
	if labyrinthGlyph {
		// Presence glow is the app icon's rounded tile, not a disc.
		r.tileGlow = canvas.NewRectangle(color.Transparent)
		r.tileHalo = canvas.NewRectangle(color.Transparent)
		r.lab = newLabyrinthDraw(enrollGeom)
		r.objects = append([]fyne.CanvasObject{r.tileHalo, r.tileGlow}, r.lab.objects()...)
		r.objects = append(r.objects, r.badgeBG, r.badgeIcon)
		return r
	}
	for range ridges {
		base := canvas.NewArc(0, 0, 0.8, colRidgeDim)
		lit := canvas.NewArc(0, 0, 0.8, colAccent)
		r.base = append(r.base, base)
		r.lit = append(r.lit, lit)
	}
	objs := []fyne.CanvasObject{r.halo, r.glow}
	for i := range ridges {
		objs = append(objs, r.base[i], r.lit[i])
	}
	objs = append(objs, r.badgeBG, r.badgeIcon)
	r.objects = objs
	return r
}

type fpRenderer struct {
	f         *Fingerprint
	halo      *canvas.Circle
	glow      *canvas.Circle
	base, lit []*canvas.Arc
	// labyrinth glyph
	lab                *labyrinthDraw
	tileGlow, tileHalo *canvas.Rectangle
	badgeBG            *canvas.Circle
	badgeIcon          *canvas.Image
	objects            []fyne.CanvasObject
	size               fyne.Size
}

func (r *fpRenderer) Destroy()                     { r.f.stopAll() }
func (r *fpRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *fpRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *fpRenderer) Layout(s fyne.Size)           { r.size = s; r.Refresh() }

func (r *fpRenderer) Refresh() {
	f := r.f
	s := r.size
	d := minf(s.Width, s.Height) - 40
	if d > f.glyphSize {
		d = f.glyphSize
	}
	if d < 40 {
		d = 40
	}
	cx, cy := s.Width/2+f.shake, s.Height/2

	litColor := colAccent
	switch f.state {
	case FPSuccess:
		litColor = colOK
	case FPError:
		litColor = colError
	}

	if r.lab != nil {
		r.layoutLabyrinth(cx, cy, d, litColor)
	} else {
		r.layoutRings(cx, cy, d, litColor)
	}

	// Completion badge, bottom-right of the glyph.
	b := d * 0.3 * f.badge
	r.badgeBG.Hidden = f.badge <= 0.01
	r.badgeIcon.Hidden = r.badgeBG.Hidden
	if f.state == FPError {
		r.badgeBG.FillColor = colError
		r.badgeIcon.Resource = theme.NewInvertedThemedResource(theme.CancelIcon())
	} else {
		r.badgeBG.FillColor = colOK
		r.badgeIcon.Resource = theme.NewInvertedThemedResource(theme.ConfirmIcon())
	}
	bx, by := cx+d*0.36-b/2, cy+d*0.36-b/2
	r.badgeBG.Resize(fyne.NewSize(b, b))
	r.badgeBG.Move(fyne.NewPos(bx, by))
	ib := b * 0.62
	r.badgeIcon.Resize(fyne.NewSize(ib, ib))
	r.badgeIcon.Move(fyne.NewPos(bx+(b-ib)/2, by+(b-ib)/2))
	r.badgeBG.Refresh()
	r.badgeIcon.Refresh()
}

// layoutLabyrinth draws the mark inside a rounded tile that breathes while
// a finger is on the sensor.
func (r *fpRenderer) layoutLabyrinth(cx, cy, d float32, litColor color.Color) {
	f := r.f
	for i, t := range []*canvas.Rectangle{r.tileGlow, r.tileHalo} {
		s := d * (0.92 + 0.08*f.pulse)
		t.FillColor = withAlpha(colAccent, uint8(22*f.pulse))
		t.StrokeColor = color.Transparent
		if i == 1 {
			s = d * (1.02 + 0.06*f.pulse)
			t.FillColor = color.Transparent
			t.StrokeColor = withAlpha(colAccent, uint8(70*f.pulse))
			t.StrokeWidth = 2
		}
		t.CornerRadius = s * 56 / 240
		t.Resize(fyne.NewSize(s, s))
		t.Move(fyne.NewPos(cx-s/2, cy-s/2))
		t.Refresh()
	}
	m := d * 0.74
	from, to := f.pending()
	base := func(i int) color.Color {
		if f.flash > 0 && i >= from && i < to {
			return mix(colRidgeDim, colWarn, 0.85*f.flash)
		}
		return colRidgeDim
	}
	r.lab.layout(fyne.NewPos(cx-m/2, cy-m/2), m, f.fill, base, litColor)
}

// layoutRings draws the original concentric-ring fingerprint.
func (r *fpRenderer) layoutRings(cx, cy, d float32, litColor color.Color) {
	f := r.f
	// Presence glow: a soft disc behind the glyph that breathes.
	g := d * (0.92 + 0.08*f.pulse)
	r.glow.FillColor = withAlpha(colAccent, uint8(22*f.pulse))
	r.glow.Resize(fyne.NewSize(g, g))
	r.glow.Move(fyne.NewPos(cx-g/2, cy-g/2))
	h := d * (1.02 + 0.06*f.pulse)
	r.halo.FillColor = color.Transparent
	r.halo.StrokeColor = withAlpha(colAccent, uint8(70*f.pulse))
	r.halo.StrokeWidth = 2
	r.halo.Resize(fyne.NewSize(h, h))
	r.halo.Move(fyne.NewPos(cx-h/2, cy-h/2))

	maxR := d / 2
	gap := maxR / (rings + 0.3)
	width := gap * 0.42
	for i, rd := range ridges {
		rad := gap*float32(rd.ring+1) + width/2
		cut := (rad - width) / rad
		for _, a := range []*canvas.Arc{r.base[i], r.lit[i]} {
			a.CutoutRatio = cut
			a.CornerRadius = width / 2
			a.Resize(fyne.NewSize(rad*2, rad*2))
			a.Move(fyne.NewPos(cx-rad, cy-rad))
		}
		r.base[i].StartAngle, r.base[i].EndAngle = rd.start, rd.end
		r.base[i].FillColor = colRidgeDim
		fill := f.fill[i]
		r.lit[i].Hidden = fill <= 0.001
		r.lit[i].StartAngle = rd.start
		r.lit[i].EndAngle = rd.start + (rd.end-rd.start)*fill
		r.lit[i].FillColor = litColor
		r.base[i].Refresh()
		r.lit[i].Refresh()
	}
	r.glow.Refresh()
	r.halo.Refresh()
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}
