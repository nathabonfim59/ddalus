package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// pageHeader lays out a page title + optional subtitle on the left and an
// optional contextual action (like "Test sensor" or "Refresh") on the right.
func pageHeader(title, subtitle string, right fyne.CanvasObject) fyne.CanvasObject {
	t := canvas.NewText(title, colText)
	t.TextSize = textPageTitle
	t.TextStyle = fyne.TextStyle{Bold: true}
	var titleRow fyne.CanvasObject = t
	if right != nil {
		// The action sits on the title's line, not centred on the block.
		titleRow = container.NewBorder(nil, nil, nil, right, t)
	}
	objs := []fyne.CanvasObject{titleRow}
	if subtitle != "" {
		objs = append(objs, flush(muted(subtitle)))
	}
	objs = append(objs, vSpacer(10))
	return container.NewVBox(objs...)
}

// flush cancels a label's inner padding so its text starts on the same
// edge as the canvas.Text titles around it.
func flush(o fyne.CanvasObject) fyne.CanvasObject {
	if _, ok := o.(*widget.Label); !ok {
		return o
	}
	p := theme.InnerPadding()
	return inset(-p/2, -p, -p/2, -p, o)
}

// flushAll applies flush to every direct child.
func flushAll(objs []fyne.CanvasObject) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(objs))
	for i, o := range objs {
		out[i] = flush(o)
	}
	return out
}

// heading is a convenience wrapper for a simple header without a right action.
func heading(title, subtitle string) fyne.CanvasObject {
	return pageHeader(title, subtitle, nil)
}

// sectionLabel is a quiet uppercase section header that groups related cards.
func sectionLabel(s string) fyne.CanvasObject {
	t := canvas.NewText(strings.ToUpper(s), colTextMuted)
	t.TextSize = textOverline
	t.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewVBox(vSpacer(14), t, vSpacer(0))
}

// sectionTitle is a bold card title.
func sectionTitle(s string) *canvas.Text {
	t := canvas.NewText(s, colText)
	t.TextSize = textCardTitle
	t.TextStyle = fyne.TextStyle{Bold: true}
	return t
}

// muted is wrapped, low-emphasis body text.
func muted(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	l.Importance = widget.LowImportance
	return l
}

// body is wrapped body text.
func body(s string) *widget.Label {
	l := widget.NewLabel(s)
	l.Wrapping = fyne.TextWrapWord
	return l
}

func vSpacer(h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(0, h))
	return r
}

func hSpacer(w float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, 0))
	return r
}

// insetLayout adds explicit horizontal/vertical padding around a single child.
type insetLayout struct {
	top, right, bottom, left float32
}

func (l insetLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.NewSize(l.left+l.right, l.top+l.bottom)
	}
	ms := objs[0].MinSize()
	return fyne.NewSize(ms.Width+l.left+l.right, ms.Height+l.top+l.bottom)
}

func (l insetLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	if len(objs) == 0 {
		return
	}
	w := s.Width - l.left - l.right
	h := s.Height - l.top - l.bottom
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	objs[0].Move(fyne.NewPos(l.left, l.top))
	objs[0].Resize(fyne.NewSize(w, h))
}

func inset(top, right, bottom, left float32, child fyne.CanvasObject) fyne.CanvasObject {
	return container.New(insetLayout{top, right, bottom, left}, child)
}

// fixedWidthLayout constrains a single child to a fixed width while respecting
// its natural minimum height (unlike GridWrapLayout with height 0).
type fixedWidthLayout struct {
	width float32
}

func (l fixedWidthLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.NewSize(l.width, 0)
	}
	// Resize first if needed? MinSize of wrapped labels uses current width,
	// so report l.width and the child's MinSize height.
	ms := objs[0].MinSize()
	return fyne.NewSize(l.width, ms.Height)
}

func (l fixedWidthLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	if len(objs) == 0 {
		return
	}
	w := l.width
	if s.Width < w && s.Width > 0 {
		w = s.Width
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(w, s.Height))
}

func fixedWidth(w float32, child fyne.CanvasObject) fyne.CanvasObject {
	return container.New(fixedWidthLayout{width: w}, child)
}

// maxWidthLayout caps a child's width for comfortable reading on wide windows
// while left-aligning cleanly with the page margin.
type maxWidthLayout struct {
	maxW float32
}

func (l maxWidthLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.NewSize(0, 0)
	}
	ms := objs[0].MinSize()
	if ms.Width > l.maxW {
		ms.Width = l.maxW
	}
	return ms
}

func (l maxWidthLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	if len(objs) == 0 {
		return
	}
	w := s.Width
	if w > l.maxW {
		w = l.maxW
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(w, s.Height))
}

func maxWidth(w float32, child fyne.CanvasObject) fyne.CanvasObject {
	return container.New(maxWidthLayout{maxW: w}, child)
}

// card wraps content in a warm elevated rounded surface.
func card(content ...fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(colSurface)
	bg.CornerRadius = radiusCard
	bg.StrokeColor = colOutline
	bg.StrokeWidth = 1
	inner := inset(18, 20, 18, 20, container.NewVBox(flushAll(content)...))
	return container.NewStack(bg, inner)
}

// cards stacks cards with one consistent gap.
func cards(objs ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedVBoxLayout(10), objs...)
}

// infoBanner renders a calm, low-weight informational note, so explanations
// never look like interactive settings cards.
func infoBanner(title, text string) fyne.CanvasObject {
	bg := canvas.NewRectangle(colSurfaceSub)
	bg.CornerRadius = radiusCard
	bg.StrokeColor = colOutline
	bg.StrokeWidth = 1

	ic := canvas.NewImageFromResource(icon("info", colTextMuted))
	ic.FillMode = canvas.ImageFillContain
	ic.SetMinSize(fyne.NewSize(16, 16))

	t := canvas.NewText(title, colText)
	t.TextSize = textBody
	t.TextStyle = fyne.TextStyle{Bold: true}
	content := container.NewBorder(nil, nil,
		container.NewVBox(inset(2, 10, 0, 0, ic)), nil,
		container.NewVBox(t, flush(muted(text))))
	return container.NewStack(bg, inset(14, 20, 14, 16, content))
}

// Status levels for chips and indicators.
type level int

const (
	lvOK level = iota
	lvWarn
	lvOff
	lvInfo
	lvSoon
	lvErr
)

func levelColor(l level) color.NRGBA {
	switch l {
	case lvOK:
		return colOK
	case lvWarn:
		return colWarn
	case lvErr:
		return colError
	}
	// Off, info and "coming soon" are neutral: colour is reserved for state
	// that needs attention or confirms success.
	return colTextMuted
}

// chip is a compact rounded status pill.
type chip struct {
	widget.BaseWidget
	text  string
	level level
}

func newChip(text string, l level) *chip {
	c := &chip{text: text, level: l}
	c.ExtendBaseWidget(c)
	return c
}

func (c *chip) Set(text string, l level) {
	c.text, c.level = text, l
	c.Refresh()
}

func (c *chip) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	t := canvas.NewText("", colText)
	t.TextSize = textMeta
	t.TextStyle = fyne.TextStyle{Bold: true}
	r := &chipRenderer{c: c, bg: bg, t: t}
	r.Refresh()
	return r
}

type chipRenderer struct {
	c  *chip
	bg *canvas.Rectangle
	t  *canvas.Text
}

func (r *chipRenderer) Destroy()                     {}
func (r *chipRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.t} }
func (r *chipRenderer) MinSize() fyne.Size {
	ts := r.t.MinSize()
	return fyne.NewSize(ts.Width+18, ts.Height+6)
}
func (r *chipRenderer) Layout(s fyne.Size) {
	r.bg.Resize(s)
	r.bg.CornerRadius = s.Height / 2
	ts := r.t.MinSize()
	r.t.Move(fyne.NewPos((s.Width-ts.Width)/2, (s.Height-ts.Height)/2))
	r.t.Resize(ts)
}
func (r *chipRenderer) Refresh() {
	c := levelColor(r.c.level)
	r.t.Text = r.c.text
	r.t.Color = c
	r.bg.FillColor = withAlpha(c, 0x1f)
	r.t.Refresh()
	r.bg.Refresh()
}

// titleRow is a card title followed by its status chip.
func titleRow(title string, c *chip) fyne.CanvasObject {
	return titleActionRow(title, c, nil)
}

// titleActionRow lays out a card title with its status chip right after it,
// and the card's action on the right edge. The chip never moves to the
// right, so every card reads the same way.
func titleActionRow(title string, c *chip, action fyne.CanvasObject) fyne.CanvasObject {
	left := container.NewHBox(container.NewCenter(sectionTitle(title)), hSpacer(2), container.NewCenter(c))
	if action == nil {
		// Keep the row as tall as one with a button, so card tops line up.
		return container.NewStack(vSpacer(36), left)
	}
	return container.NewBorder(nil, nil, nil, container.NewCenter(action), left)
}

// checkRow is one line of a checklist. Completed items show a crisp green dot;
// incomplete items show a calm muted ring (or amber dot when warn is true).
func checkRow(ok bool, text string) fyne.CanvasObject {
	return checkRowLevel(ok, false, text)
}

func checkRowWarn(ok bool, text string) fyne.CanvasObject {
	return checkRowLevel(ok, true, text)
}

func checkRowLevel(ok, warn bool, text string) fyne.CanvasObject {
	dot := canvas.NewCircle(color.Transparent)
	if ok {
		dot.FillColor = colOK
	} else if warn {
		dot.FillColor = colWarn
	} else {
		dot.FillColor = color.Transparent
		dot.StrokeColor = colTextMuted
		dot.StrokeWidth = 1.6
	}
	holder := container.New(layout.NewGridWrapLayout(fyne.NewSize(8, 8)), dot)
	lbl := body(text)
	if !ok && !warn {
		lbl.Importance = widget.LowImportance
	}
	return container.NewBorder(nil, nil, inset(0, 3, 0, 0, container.NewCenter(holder)), nil, flush(lbl))
}

// bulletRow is a plain list item: a small neutral dot, no state colour.
func bulletRow(text string) fyne.CanvasObject {
	dot := canvas.NewCircle(colTextMuted)
	holder := container.New(layout.NewGridWrapLayout(fyne.NewSize(5, 5)), dot)
	return container.NewBorder(nil, nil, inset(0, 5, 0, 1, container.NewCenter(holder)), nil, flush(body(text)))
}

// checklist stacks check rows tighter than the card's own rhythm.
func checklist(rows ...fyne.CanvasObject) fyne.CanvasObject {
	return inset(2, 0, 2, 0, container.New(layout.NewCustomPaddedVBoxLayout(2), rows...))
}

// codeBlock shows copyable monospace text with a compact Copy button.
func codeBlock(s string) fyne.CanvasObject {
	e := widget.NewMultiLineEntry()
	e.SetText(s)
	e.TextStyle = fyne.TextStyle{Monospace: true}
	e.Wrapping = fyne.TextWrapOff
	e.SetMinRowsVisible(minInt(countLines(s), 8))
	copyBtn := widget.NewButton("Copy", func() {
		if app := fyne.CurrentApp(); app != nil {
			app.Clipboard().SetContent(s)
		}
	})
	copyBtn.Importance = widget.LowImportance
	return container.NewBorder(nil, nil, nil, container.NewVBox(copyBtn), e)
}

func countLines(s string) int {
	n := 1
	for _, c := range s {
		if c == '\n' {
			n++
		}
	}
	return n
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// scrollPage scrolls content vertically, keeping cards clear of the
// scrollbar on the right and constrained to a comfortable reading width.
func scrollPage(content fyne.CanvasObject) fyne.CanvasObject {
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(fyne.NewSize(14, 0))
	return container.NewVScroll(container.NewBorder(nil, nil, nil, spacer, maxWidth(820, content)))
}

// guide is a collapsible section for manual steps: a quiet disclosure row
// (› collapsed, ⌄ expanded) that reveals its content below.
func guide(title string, content ...fyne.CanvasObject) fyne.CanvasObject {
	body := inset(4, 0, 2, 0, container.NewVBox(flushAll(content)...))
	body.Hide()
	d := newDisclosure(title, func(open bool) {
		if open {
			body.Show()
		} else {
			body.Hide()
		}
	})
	return container.NewVBox(d, body)
}

// disclosure is the clickable, keyboard-focusable header of a guide.
type disclosure struct {
	widget.BaseWidget
	title    string
	open     bool
	hovered  bool
	focused  bool
	onToggle func(open bool)
}

func newDisclosure(title string, onToggle func(bool)) *disclosure {
	d := &disclosure{title: title, onToggle: onToggle}
	d.ExtendBaseWidget(d)
	return d
}

func (d *disclosure) toggle() {
	d.open = !d.open
	d.Refresh()
	if d.onToggle != nil {
		d.onToggle(d.open)
	}
}

func (d *disclosure) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp(); c != nil {
		if w := c.Driver().CanvasForObject(d); w != nil {
			w.Focus(d)
		}
	}
	d.toggle()
}
func (d *disclosure) MouseIn(*desktop.MouseEvent)    { d.hovered = true; d.Refresh() }
func (d *disclosure) MouseMoved(*desktop.MouseEvent) {}
func (d *disclosure) MouseOut()                      { d.hovered = false; d.Refresh() }
func (d *disclosure) Cursor() desktop.Cursor         { return desktop.PointerCursor }
func (d *disclosure) FocusGained()                   { d.focused = true; d.Refresh() }
func (d *disclosure) FocusLost()                     { d.focused = false; d.Refresh() }
func (d *disclosure) TypedRune(r rune) {
	if r == ' ' {
		d.toggle()
	}
}
func (d *disclosure) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		d.toggle()
	}
}

func (d *disclosure) CreateRenderer() fyne.WidgetRenderer {
	ring := canvas.NewRectangle(color.Transparent)
	ring.CornerRadius = radiusSmall
	ring.StrokeWidth = 2
	ic := canvas.NewImageFromResource(icon("chevron-r", colTextMuted))
	ic.FillMode = canvas.ImageFillContain
	t := canvas.NewText(d.title, colTextMuted)
	t.TextSize = textSmall
	r := &disclosureRenderer{d: d, ring: ring, ic: ic, t: t}
	r.Refresh()
	return r
}

type disclosureRenderer struct {
	d    *disclosure
	ring *canvas.Rectangle
	ic   *canvas.Image
	t    *canvas.Text
}

func (r *disclosureRenderer) Destroy() {}
func (r *disclosureRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.ring, r.ic, r.t}
}
func (r *disclosureRenderer) MinSize() fyne.Size {
	ts := r.t.MinSize()
	return fyne.NewSize(14+6+ts.Width+4, 28)
}
func (r *disclosureRenderer) Layout(s fyne.Size) {
	ts := r.t.MinSize()
	w := 14 + 6 + ts.Width
	r.ring.Move(fyne.NewPos(-6, 0))
	r.ring.Resize(fyne.NewSize(w+12, s.Height))
	r.ic.Move(fyne.NewPos(0, (s.Height-14)/2))
	r.ic.Resize(fyne.NewSize(14, 14))
	r.t.Move(fyne.NewPos(20, (s.Height-ts.Height)/2))
	r.t.Resize(ts)
}
func (r *disclosureRenderer) Refresh() {
	c := colTextMuted
	if r.d.hovered || r.d.focused || r.d.open {
		c = colText
	}
	name := "chevron-r"
	if r.d.open {
		name = "chevron-d"
	}
	r.ic.Resource = icon(name, c)
	r.t.Text = r.d.title
	r.t.Color = c
	r.ring.StrokeColor = color.Transparent
	if r.d.focused {
		r.ring.StrokeColor = colAccent
	}
	r.ring.Refresh()
	r.ic.Refresh()
	r.t.Refresh()
}

// --------------------------------------------------------------- brandMark

// brandMark draws the ddalus logo by rasterising the app icon itself
// (appicon.svg), so sidebar, About page and dock show the same picture.
// It is one image rather than strokes: Fyne snaps each rectangle up to a
// whole pixel, which at this size pushed a stroke-built mark a pixel or two
// right and down inside its tile.
type brandMark struct {
	widget.BaseWidget
	size float32
}

func newBrandMark(size float32) *brandMark {
	b := &brandMark{size: size}
	b.ExtendBaseWidget(b)
	return b
}

func (b *brandMark) MinSize() fyne.Size { return fyne.NewSize(b.size, b.size) }

func (b *brandMark) CreateRenderer() fyne.WidgetRenderer {
	img := canvas.NewImageFromResource(appIcon)
	img.FillMode = canvas.ImageFillContain
	return &brandMarkRenderer{b: b, img: img}
}

type brandMarkRenderer struct {
	b   *brandMark
	img *canvas.Image
}

func (r *brandMarkRenderer) Destroy()                     {}
func (r *brandMarkRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.img} }
func (r *brandMarkRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *brandMarkRenderer) Refresh()                     { r.img.Refresh() }
func (r *brandMarkRenderer) Layout(s fyne.Size) {
	// The icon's tile is 240 of its 256 units; draw the SVG 256/240 larger
	// so the tile itself fills the widget.
	d := minf(s.Width, s.Height) * 256 / 240
	r.img.Resize(fyne.NewSize(d, d))
	r.img.Move(fyne.NewPos((s.Width-d)/2, (s.Height-d)/2))
}

// ----------------------------------------------------------------- navItem

// navItem is a sidebar row: line icon + label + optional trailing count.
// Active and hover are neutral fills; the active row is also bold.
type navItem struct {
	widget.BaseWidget
	label   string
	icon    string
	badge   string
	active  bool
	hovered bool
	subtle  bool // lower visual weight for footer items like About
	onTap   func()
}

func newNavItem(label, icon string, onTap func()) *navItem {
	n := &navItem{label: label, icon: icon, onTap: onTap}
	n.ExtendBaseWidget(n)
	return n
}

func (n *navItem) SetActive(active bool) {
	if n.active == active {
		return
	}
	n.active = active
	n.Refresh()
}

func (n *navItem) SetBadge(badge string) {
	if n.badge == badge {
		return
	}
	n.badge = badge
	n.Refresh()
}

func (n *navItem) Tapped(*fyne.PointEvent) {
	if n.onTap != nil {
		n.onTap()
	}
}
func (n *navItem) MouseIn(*desktop.MouseEvent)    { n.hovered = true; n.Refresh() }
func (n *navItem) MouseMoved(*desktop.MouseEvent) {}
func (n *navItem) MouseOut()                      { n.hovered = false; n.Refresh() }
func (n *navItem) Cursor() desktop.Cursor         { return desktop.PointerCursor }

func (n *navItem) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = radiusControl
	ic := canvas.NewImageFromResource(icon(n.icon, colTextMuted))
	ic.FillMode = canvas.ImageFillContain
	lbl := canvas.NewText(n.label, colText)
	lbl.TextSize = textBody
	bdg := canvas.NewText(n.badge, colTextMuted)
	bdg.TextSize = textMeta
	r := &navItemRenderer{n: n, bg: bg, ic: ic, lbl: lbl, bdg: bdg}
	r.objects = []fyne.CanvasObject{bg, ic, lbl, bdg}
	r.Refresh()
	return r
}

type navItemRenderer struct {
	n       *navItem
	bg      *canvas.Rectangle
	ic      *canvas.Image
	lbl     *canvas.Text
	bdg     *canvas.Text
	objects []fyne.CanvasObject
}

func (r *navItemRenderer) Destroy()                     {}
func (r *navItemRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *navItemRenderer) MinSize() fyne.Size {
	return fyne.NewSize(180, 36)
}
func (r *navItemRenderer) Layout(s fyne.Size) {
	r.bg.Resize(s)
	r.bg.Move(fyne.NewPos(0, 0))

	const icSize = float32(18)
	r.ic.Resize(fyne.NewSize(icSize, icSize))
	r.ic.Move(fyne.NewPos(10, (s.Height-icSize)/2))

	ls := r.lbl.MinSize()
	r.lbl.Resize(ls)
	r.lbl.Move(fyne.NewPos(10+icSize+10, (s.Height-ls.Height)/2))

	bs := r.bdg.MinSize()
	r.bdg.Resize(bs)
	r.bdg.Move(fyne.NewPos(s.Width-bs.Width-12, (s.Height-bs.Height)/2))
}

func (r *navItemRenderer) Refresh() {
	n := r.n
	r.lbl.Text = n.label
	r.bdg.Text = n.badge
	r.bdg.Hidden = n.badge == ""
	r.lbl.TextStyle = fyne.TextStyle{Bold: n.active}
	r.lbl.Color = colText
	if n.subtle && !n.active {
		r.lbl.Color = colTextMuted
	}
	iconColor := colTextMuted
	switch {
	case n.active:
		r.bg.FillColor = colRowActive
		iconColor = colText
	case n.hovered:
		r.bg.FillColor = colRowHover
		iconColor = colText
	default:
		r.bg.FillColor = color.Transparent
	}
	r.ic.Resource = icon(n.icon, iconColor)
	for _, o := range r.objects {
		o.Refresh()
	}
}

// ---------------------------------------------------------------- stepDots

// stepDots shows concrete enrollment progress as a row of rounded pills/dots
// (e.g. 4 of 9 touches filled) so progress feels tangible and encouraging.
type stepDots struct {
	widget.BaseWidget
	done, total int
	state       FingerprintState
}

func newStepDots(total int) *stepDots {
	if total < 1 {
		total = 1
	}
	s := &stepDots{total: total}
	s.ExtendBaseWidget(s)
	return s
}

func (s *stepDots) Set(done, total int, st FingerprintState) {
	if total < 1 {
		total = 1
	}
	s.done, s.total, s.state = done, total, st
	s.Refresh()
}

func (s *stepDots) MinSize() fyne.Size {
	w := float32(s.total)*16 + float32(s.total-1)*6
	return fyne.NewSize(w, 10)
}

func (s *stepDots) CreateRenderer() fyne.WidgetRenderer {
	dots := make([]*canvas.Rectangle, s.total)
	objs := make([]fyne.CanvasObject, s.total)
	for i := range dots {
		d := canvas.NewRectangle(colRidgeDim)
		d.CornerRadius = radiusSmall
		dots[i] = d
		objs[i] = d
	}
	r := &stepDotsRenderer{s: s, dots: dots, objects: objs}
	r.Refresh()
	return r
}

type stepDotsRenderer struct {
	s       *stepDots
	dots    []*canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *stepDotsRenderer) Destroy()                     {}
func (r *stepDotsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *stepDotsRenderer) MinSize() fyne.Size           { return r.s.MinSize() }
func (r *stepDotsRenderer) Layout(sz fyne.Size) {
	n := len(r.dots)
	if n == 0 {
		return
	}
	const gap = float32(6)
	const dotH = float32(7)
	dotW := (sz.Width - gap*float32(n-1)) / float32(n)
	if dotW > 20 {
		dotW = 20
	}
	totalW := dotW*float32(n) + gap*float32(n-1)
	ox := (sz.Width - totalW) / 2
	oy := (sz.Height - dotH) / 2
	for i, d := range r.dots {
		d.Resize(fyne.NewSize(dotW, dotH))
		d.Move(fyne.NewPos(ox+float32(i)*(dotW+gap), oy))
		d.CornerRadius = dotH / 2
	}
}
func (r *stepDotsRenderer) Refresh() {
	fill := colAccent
	switch r.s.state {
	case FPSuccess:
		fill = colOK
	case FPError:
		fill = colError
	}
	for i, d := range r.dots {
		if i < r.s.done {
			d.FillColor = fill
		} else {
			d.FillColor = colRidgeDim
		}
		d.Refresh()
	}
}
