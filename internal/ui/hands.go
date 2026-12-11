package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

// Hand geometry in a 200×250 design box for the RIGHT hand seen from
// above (palm down), so the thumb sits on the left. The left hand mirrors it.
const handW, handH = 200, 250

type rectF struct{ x, y, w, h float32 }

var palmRect = rectF{44, 118, 128, 118}

var digitRects = map[fprint.Digit]rectF{
	fprint.Thumb:  {8, 126, 30, 80},
	fprint.Index:  {48, 38, 28, 108},
	fprint.Middle: {82, 16, 28, 128},
	fprint.Ring:   {116, 32, 28, 112},
	fprint.Little: {150, 64, 24, 86},
}

func mirror(r rectF, hand fprint.Hand) rectF {
	if hand == fprint.Left {
		r.x = handW - r.x - r.w
	}
	return r
}

// fingerButton is one tappable finger.
type fingerButton struct {
	widget.BaseWidget
	finger   fprint.Finger
	enrolled bool
	selected bool
	hovered  bool
	onTap    func(fprint.Finger)
	glow     float32 // 0..1 flash when newly enrolled
	glowAnim *fyne.Animation
}

func newFingerButton(f fprint.Finger, onTap func(fprint.Finger)) *fingerButton {
	b := &fingerButton{finger: f, onTap: onTap}
	b.ExtendBaseWidget(b)
	return b
}

func (b *fingerButton) Tapped(*fyne.PointEvent) {
	if b.onTap != nil {
		b.onTap(b.finger)
	}
}
func (b *fingerButton) MouseIn(*desktop.MouseEvent)    { b.hovered = true; b.Refresh() }
func (b *fingerButton) MouseMoved(*desktop.MouseEvent) {}
func (b *fingerButton) MouseOut()                      { b.hovered = false; b.Refresh() }
func (b *fingerButton) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (b *fingerButton) flash() {
	if b.glowAnim != nil {
		b.glowAnim.Stop()
	}
	b.glowAnim = fyne.NewAnimation(900*time.Millisecond, func(p float32) {
		b.glow = 1 - p
		b.Refresh()
	})
	b.glowAnim.Start()
}

func (b *fingerButton) CreateRenderer() fyne.WidgetRenderer {
	body := canvas.NewRectangle(colSurfaceHi)
	tipIcon := canvas.NewImageFromResource(icon("check", colOnPrimary))
	tipIcon.FillMode = canvas.ImageFillContain
	nail := canvas.NewRectangle(color.Transparent)
	r := &fingerRenderer{b: b, body: body, nail: nail, tipIcon: tipIcon}
	r.objects = []fyne.CanvasObject{body, nail, tipIcon}
	return r
}

type fingerRenderer struct {
	b       *fingerButton
	body    *canvas.Rectangle
	nail    *canvas.Rectangle
	tipIcon *canvas.Image
	objects []fyne.CanvasObject
	size    fyne.Size
}

func (r *fingerRenderer) Destroy()                     {}
func (r *fingerRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *fingerRenderer) MinSize() fyne.Size           { return fyne.NewSize(8, 8) }
func (r *fingerRenderer) Layout(s fyne.Size)           { r.size = s; r.Refresh() }

func (r *fingerRenderer) Refresh() {
	b := r.b
	s := r.size
	r.body.Resize(s)
	r.body.CornerRadius = s.Width / 2
	fill := colSurfaceHi
	switch {
	case b.enrolled:
		fill = blend(colAccent, colSurfaceHi, 0.72)
	case b.hovered:
		fill = blend(colAccent, colSurfaceHi, 0.18)
	}
	if b.glow > 0 {
		fill = blend(colOK, fill, b.glow)
	}
	r.body.FillColor = fill
	// Unset fingers need a visible edge to read as tappable (3:1 vs palm).
	r.body.StrokeColor = colControlEdge
	r.body.StrokeWidth = 1
	if b.selected {
		r.body.StrokeColor = colText
		r.body.StrokeWidth = 2.5
	} else if b.hovered {
		r.body.StrokeColor = colAccent
		r.body.StrokeWidth = 1.5
	} else if b.enrolled {
		r.body.StrokeColor = colAccent
	}

	// Subtle fingertip pad detail for unenrolled fingers so hands feel tactile.
	nw := s.Width * 0.52
	nh := s.Width * 0.44
	r.nail.Hidden = b.enrolled
	r.nail.FillColor = withAlpha(colText, 0x10)
	r.nail.CornerRadius = nw / 2
	r.nail.Resize(fyne.NewSize(nw, nh))
	r.nail.Move(fyne.NewPos((s.Width-nw)/2, s.Width*0.24))

	// A dark check on the fingertip marks added fingers: the same accent
	// as the fill, so "added" is one colour, not two.
	id := s.Width * 0.6
	r.tipIcon.Hidden = !b.enrolled
	r.tipIcon.Resize(fyne.NewSize(id, id))
	r.tipIcon.Move(fyne.NewPos((s.Width-id)/2, s.Width*0.3))

	r.body.Refresh()
	r.nail.Refresh()
	r.tipIcon.Refresh()
}

// blend returns a*t + b*(1-t).
func blend(a, b color.NRGBA, t float32) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(float32(x)*t + float32(y)*(1-t)) }
	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}

// Hands shows both hands and lets the user pick a finger.
type Hands struct {
	widget.BaseWidget
	buttons  map[fprint.Finger]*fingerButton
	palms    map[fprint.Hand]*canvas.Rectangle
	labels   map[fprint.Hand]*canvas.Text
	selected *fprint.Finger
	OnSelect func(fprint.Finger)
}

// NewHands creates the picker.
func NewHands() *Hands {
	h := &Hands{
		buttons: map[fprint.Finger]*fingerButton{},
		palms:   map[fprint.Hand]*canvas.Rectangle{},
		labels:  map[fprint.Hand]*canvas.Text{},
	}
	for _, f := range fprint.AllFingers() {
		h.buttons[f] = newFingerButton(f, h.tap)
	}
	for _, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		p := canvas.NewRectangle(colSurface)
		p.StrokeColor = colOutline
		p.StrokeWidth = 1
		h.palms[hand] = p
		t := canvas.NewText(hand.String()+" hand", colTextMuted)
		t.Alignment = fyne.TextAlignCenter
		t.TextSize = textSmall
		h.labels[hand] = t
	}
	h.ExtendBaseWidget(h)
	return h
}

func (h *Hands) tap(f fprint.Finger) {
	h.Select(f)
	if h.OnSelect != nil {
		h.OnSelect(f)
	}
}

// Select highlights f.
func (h *Hands) Select(f fprint.Finger) {
	if h.selected != nil {
		if b := h.buttons[*h.selected]; b != nil {
			b.selected = false
			b.Refresh()
		}
	}
	sel := f
	h.selected = &sel
	if b := h.buttons[f]; b != nil {
		b.selected = true
		b.Refresh()
	}
}

// SetEnrolled updates which fingers are shown as enrolled, flashing new ones.
func (h *Hands) SetEnrolled(fs []fprint.Finger) {
	set := map[fprint.Finger]bool{}
	for _, f := range fs {
		set[f] = true
	}
	for f, b := range h.buttons {
		was := b.enrolled
		b.enrolled = set[f]
		if b.enrolled && !was {
			b.flash()
		}
		b.Refresh()
	}
}

func (h *Hands) MinSize() fyne.Size { return fyne.NewSize(handW*2*0.9+48, handH*0.9+36) }

func (h *Hands) CreateRenderer() fyne.WidgetRenderer {
	r := &handsRenderer{h: h}
	for _, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		r.objects = append(r.objects, h.palms[hand])
		for _, d := range fprint.Digits {
			r.objects = append(r.objects, h.buttons[fprint.Finger{Hand: hand, Digit: d}])
		}
		r.objects = append(r.objects, h.labels[hand])
	}
	return r
}

type handsRenderer struct {
	h       *Hands
	objects []fyne.CanvasObject
}

func (r *handsRenderer) Destroy()                     {}
func (r *handsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *handsRenderer) MinSize() fyne.Size           { return r.h.MinSize() }
func (r *handsRenderer) Refresh() {
	for _, o := range r.objects {
		o.Refresh()
	}
}

func (r *handsRenderer) Layout(s fyne.Size) {
	const gapBetween = 48
	const labelH = 28
	scale := minf((s.Width-gapBetween)/(handW*2), (s.Height-labelH)/handH)
	if scale > 1.5 {
		scale = 1.5
	}
	if scale < 0.5 {
		scale = 0.5
	}
	total := handW*2*scale + gapBetween
	ox := (s.Width - total) / 2
	oy := (s.Height - (handH*scale + labelH)) / 2
	for i, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		hx := ox + float32(i)*(handW*scale+gapBetween)
		place := func(o fyne.CanvasObject, rr rectF) {
			rr = mirror(rr, hand)
			o.Move(fyne.NewPos(hx+rr.x*scale, oy+rr.y*scale))
			o.Resize(fyne.NewSize(rr.w*scale, rr.h*scale))
		}
		palm := r.h.palms[hand]
		place(palm, palmRect)
		palm.CornerRadius = 46 * scale
		for _, d := range fprint.Digits {
			place(r.h.buttons[fprint.Finger{Hand: hand, Digit: d}], digitRects[d])
		}
		lbl := r.h.labels[hand]
		lbl.Move(fyne.NewPos(hx, oy+handH*scale+8))
		lbl.Resize(fyne.NewSize(handW*scale, labelH-8))
	}
}
