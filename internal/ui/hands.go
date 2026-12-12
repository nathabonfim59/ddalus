package ui

import (
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/nathabonfim59/ddalus/internal/fprint"
)

// Hand geometry in a 240×290 design box for the RIGHT hand seen from
// above (palm down), so the thumb sits on the left. The left hand mirrors it.
// Padding around the design box gives room for the active ambient glow halo
// without clipping at the raster edges.
const (
	handDesignW = 240.0
	handDesignH = 290.0
	handPadX    = 36.0
	handPadTop  = 28.0
	handPadBot  = 8.0
	handBoxW    = handDesignW + 2*handPadX
	handBoxH    = handDesignH + handPadTop + handPadBot
)

type vec2 struct{ x, y float64 }

type cubicSeg struct{ p0, p1, p2, p3 vec2 }

// Anatomical right-hand silhouette (dorsal view, thumb on the left).
var handCubics = []cubicSeg{
	{vec2{74, 282}, vec2{73, 256}, vec2{65, 234}, vec2{52, 212}},
	{vec2{52, 212}, vec2{39, 190}, vec2{24, 172}, vec2{16, 156}},
	{vec2{16, 156}, vec2{10, 144}, vec2{14, 131}, vec2{25, 129}},
	{vec2{25, 129}, vec2{36, 127}, vec2{46, 135}, vec2{57, 148}},
	{vec2{57, 148}, vec2{64, 156}, vec2{69, 159}, vec2{72, 153}},
	{vec2{72, 153}, vec2{73, 136}, vec2{66, 96}, vec2{63, 54}},
	{vec2{63, 54}, vec2{62, 36}, vec2{68, 27}, vec2{78, 27}},
	{vec2{78, 27}, vec2{88, 27}, vec2{93, 37}, vec2{94, 54}},
	{vec2{94, 54}, vec2{95, 82}, vec2{96, 104}, vec2{99, 107}},
	{vec2{99, 107}, vec2{102, 109}, vec2{104, 105}, vec2{104, 94}},
	{vec2{104, 94}, vec2{104, 70}, vec2{105, 40}, vec2{106, 25}},
	{vec2{106, 25}, vec2{107, 13}, vec2{113, 8}, vec2{122, 8}},
	{vec2{122, 8}, vec2{131, 8}, vec2{137, 15}, vec2{137, 28}},
	{vec2{137, 28}, vec2{137, 52}, vec2{136, 86}, vec2{136, 105}},
	{vec2{136, 105}, vec2{136, 111}, vec2{140, 113}, vec2{143, 107}},
	{vec2{143, 107}, vec2{146, 86}, vec2{150, 54}, vec2{153, 38}},
	{vec2{153, 38}, vec2{155, 25}, vec2{162, 20}, vec2{171, 22}},
	{vec2{171, 22}, vec2{180, 24}, vec2{184, 34}, vec2{181, 50}},
	{vec2{181, 50}, vec2{177, 74}, vec2{172, 104}, vec2{170, 119}},
	{vec2{170, 119}, vec2{170, 124}, vec2{174, 126}, vec2{177, 121}},
	{vec2{177, 121}, vec2{182, 104}, vec2{189, 82}, vec2{194, 69}},
	{vec2{194, 69}, vec2{198, 58}, vec2{207, 55}, vec2{214, 60}},
	{vec2{214, 60}, vec2{221, 65}, vec2{221, 77}, vec2{217, 91}},
	{vec2{217, 91}, vec2{211, 114}, vec2{204, 146}, vec2{198, 178}},
	{vec2{198, 178}, vec2{192, 206}, vec2{184, 232}, vec2{174, 256}},
	{vec2{174, 256}, vec2{169, 266}, vec2{167, 274}, vec2{166, 282}},
}

type fingerGeom struct {
	digit     fprint.Digit
	poly      []vec2  // generous clip polygon in right-hand design coords
	gradStart vec2    // fingertip start of partial gradient
	gradEnd   vec2    // base fade-out end of partial gradient
	tipCenter vec2    // center of fingertip pad / checkmark
	tipAngle  float64 // degrees
	nailRx    float64
	nailRy    float64
}

var fingerGeoms = []fingerGeom{
	{
		digit:     fprint.Thumb,
		poly:      []vec2{{0, 115}, {62, 115}, {86, 168}, {62, 225}, {0, 190}},
		gradStart: vec2{20, 131},
		gradEnd:   vec2{62, 174},
		tipCenter: vec2{30, 143},
		tipAngle:  -38,
		nailRx:    7.5,
		nailRy:    9.2,
	},
	{
		digit:     fprint.Index,
		poly:      []vec2{{50, 18}, {99, 18}, {100, 135}, {58, 135}},
		gradStart: vec2{78, 27},
		gradEnd:   vec2{82, 114},
		tipCenter: vec2{78, 43},
		tipAngle:  -4,
		nailRx:    7.5,
		nailRy:    9.0,
	},
	{
		digit:     fprint.Middle,
		poly:      []vec2{{98, 0}, {142, 0}, {140, 126}, {98, 126}},
		gradStart: vec2{122, 8},
		gradEnd:   vec2{122, 112},
		tipCenter: vec2{122, 24},
		tipAngle:  0,
		nailRx:    7.8,
		nailRy:    9.5,
	},
	{
		digit:     fprint.Ring,
		poly:      []vec2{{140, 12}, {190, 12}, {175, 134}, {137, 128}},
		gradStart: vec2{170, 22},
		gradEnd:   vec2{157, 120},
		tipCenter: vec2{167, 37},
		tipAngle:  7,
		nailRx:    7.4,
		nailRy:    9.0,
	},
	{
		digit:     fprint.Little,
		poly:      []vec2{{172, 48}, {232, 48}, {208, 156}, {166, 144}},
		gradStart: vec2{210, 58},
		gradEnd:   vec2{186, 138},
		tipCenter: vec2{206, 73},
		tipAngle:  16,
		nailRx:    6.2,
		nailRy:    7.8,
	},
}

// Precomputed signed distance field for the right-hand silhouette at 1:1
// design-unit resolution, built once on first use. Negative inside, positive
// outside.
var (
	sdfOnce sync.Once
	sdfW    = int(handBoxW)
	sdfH    = int(handBoxH)
	sdfGrid []float32
)

func ensureHandSDF() {
	sdfOnce.Do(func() {
		const stepsPerSeg = 10
		pts := make([]vec2, 0, len(handCubics)*stepsPerSeg+2)
		for _, s := range handCubics {
			for i := 0; i < stepsPerSeg; i++ {
				t := float64(i) / stepsPerSeg
				pts = append(pts, evalCubic(s, t))
			}
		}
		pts = append(pts, handCubics[len(handCubics)-1].p3)
		// Closed polygon includes the bottom wrist edge for inside/outside test,
		// while the stroke distance skips the bottom closing edge.
		n := len(pts)

		sdfGrid = make([]float32, sdfW*sdfH)
		for py := 0; py < sdfH; py++ {
			dy := float64(py) - handPadTop + 0.5
			row := py * sdfW
			for px := 0; px < sdfW; px++ {
				dx := float64(px) - handPadX + 0.5
				minD2 := math.MaxFloat64
				inside := false
				for i := 0; i < n; i++ {
					a := pts[i]
					b := pts[(i+1)%n]
					// Ray cast for even-odd inside test.
					if (a.y > dy) != (b.y > dy) {
						ix := a.x + (dy-a.y)*(b.x-a.x)/(b.y-a.y)
						if dx < ix {
							inside = !inside
						}
					}
					// Skip the bottom wrist closing segment for contour distance
					// so the wrist fades out cleanly without a bottom stroke.
					if i == n-1 {
						continue
					}
					d2 := pointSegDist2(dx, dy, a.x, a.y, b.x, b.y)
					if d2 < minD2 {
						minD2 = d2
					}
				}
				d := math.Sqrt(minD2)
				if inside {
					d = -d
				}
				sdfGrid[row+px] = float32(d)
			}
		}
	})
}

func sampleHandSDF(dx, dy float64) float64 {
	ensureHandSDF()
	fx := dx + handPadX - 0.5
	fy := dy + handPadTop - 0.5
	if fx < 0 || fy < 0 || fx >= float64(sdfW-1) || fy >= float64(sdfH-1) {
		return 100
	}
	x0 := int(fx)
	y0 := int(fy)
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	row0 := y0 * sdfW
	row1 := row0 + sdfW
	a := float64(sdfGrid[row0+x0])
	b := float64(sdfGrid[row0+x0+1])
	c := float64(sdfGrid[row1+x0])
	d := float64(sdfGrid[row1+x0+1])
	return (a*(1-tx)+b*tx)*(1-ty) + (c*(1-tx)+d*tx)*ty
}

func evalCubic(s cubicSeg, t float64) vec2 {
	u := 1 - t
	u2, t2 := u*u, t*t
	u3, t3 := u2*u, t2*t
	return vec2{
		x: u3*s.p0.x + 3*u2*t*s.p1.x + 3*u*t2*s.p2.x + t3*s.p3.x,
		y: u3*s.p0.y + 3*u2*t*s.p1.y + 3*u*t2*s.p2.y + t3*s.p3.y,
	}
}

func pointSegDist2(px, py, ax, ay, bx, by float64) float64 {
	abx, aby := bx-ax, by-ay
	l2 := abx*abx + aby*aby
	if l2 == 0 {
		dx, dy := px-ax, py-ay
		return dx*dx + dy*dy
	}
	t := ((px-ax)*abx + (py-ay)*aby) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	cx, cy := ax+t*abx, ay+t*aby
	dx, dy := px-cx, py-cy
	return dx*dx + dy*dy
}

func pointInPoly(px, py float64, poly []vec2) bool {
	inside := false
	n := len(poly)
	for i, j := 0, n-1; i < n; j, i = i, i+1 {
		a, b := poly[j], poly[i]
		if (a.y > py) != (b.y > py) {
			ix := a.x + (py-a.y)*(b.x-a.x)/(b.y-a.y)
			if px < ix {
				inside = !inside
			}
		}
	}
	return inside
}

// hitTestDigit returns the finger under right-hand design coordinates (dx, dy).
func hitTestDigit(dx, dy float64) (fprint.Digit, bool) {
	if sampleHandSDF(dx, dy) > 5.0 {
		return 0, false
	}
	for _, fg := range fingerGeoms {
		if pointInPoly(dx, dy, fg.poly) {
			return fg.digit, true
		}
	}
	return 0, false
}

// ------------------------------------------------------------------ rendering

type rgbaF struct{ r, g, b, a float64 }

func hexRGBA(r, g, b uint8, a float64) rgbaF {
	return rgbaF{float64(r) / 255, float64(g) / 255, float64(b) / 255, a}
}

func lerpColor(a, b rgbaF, t float64) rgbaF {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return rgbaF{
		r: a.r + (b.r-a.r)*t,
		g: a.g + (b.g-a.g)*t,
		b: a.b + (b.b-a.b)*t,
		a: a.a + (b.a-a.a)*t,
	}
}

type colorStop struct {
	t float64
	c rgbaF
}

func sampleStops(stops []colorStop, t float64) rgbaF {
	if t <= stops[0].t {
		return stops[0].c
	}
	last := stops[len(stops)-1]
	if t >= last.t {
		return last.c
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			s0, s1 := stops[i-1], stops[i]
			u := (t - s0.t) / (s1.t - s0.t)
			return lerpColor(s0.c, s1.c, u)
		}
	}
	return last.c
}

func smoothstep(edge0, edge1, x float64) float64 {
	t := (x - edge0) / (edge1 - edge0)
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func blendOver(dst, src rgbaF) rgbaF {
	if src.a <= 0 {
		return dst
	}
	outA := src.a + dst.a*(1-src.a)
	if outA <= 0 {
		return rgbaF{}
	}
	return rgbaF{
		r: (src.r*src.a + dst.r*dst.a*(1-src.a)) / outA,
		g: (src.g*src.a + dst.g*dst.a*(1-src.a)) / outA,
		b: (src.b*src.a + dst.b*dst.a*(1-src.a)) / outA,
		a: outA,
	}
}

func projT(dx, dy float64, a, b vec2) float64 {
	vx, vy := b.x-a.x, b.y-a.y
	l2 := vx*vx + vy*vy
	if l2 == 0 {
		return 0
	}
	return ((dx-a.x)*vx + (dy-a.y)*vy) / l2
}

// Option 3C ("Aurora Glass + Semantic Added") palettes.
var (
	glassBaseStops = []colorStop{
		{0.00, hexRGBA(0x3f, 0x48, 0x5e, 1)},
		{0.42, hexRGBA(0x2c, 0x33, 0x42, 1)},
		{0.82, hexRGBA(0x22, 0x27, 0x31, 1)},
		{1.00, hexRGBA(0x1f, 0x23, 0x2b, 1)},
	}
	glassStrokeStops = []colorStop{
		{0.00, hexRGBA(0x9a, 0xa7, 0xc2, 0.82)},
		{0.50, hexRGBA(0x53, 0x5e, 0x75, 0.50)},
		{1.00, hexRGBA(0x2c, 0x32, 0x40, 0.00)},
	}
	activeFillStops = []colorStop{
		{0.00, hexRGBA(0xd8, 0xf4, 0xff, 1.00)},
		{0.24, hexRGBA(0x6c, 0xae, 0xff, 0.96)},
		{0.62, hexRGBA(0x5a, 0x76, 0xe8, 0.46)},
		{0.96, hexRGBA(0x5a, 0x76, 0xe8, 0.00)},
	}
	activeRimStops = []colorStop{
		{0.00, hexRGBA(0xff, 0xff, 0xff, 1.00)},
		{0.46, hexRGBA(0xb8, 0xe4, 0xff, 0.82)},
		{0.88, hexRGBA(0x6c, 0xae, 0xff, 0.00)},
	}
	enrolledFillStops = []colorStop{
		{0.00, hexRGBA(0x59, 0xd4, 0x9b, 0.72)},
		{0.48, hexRGBA(0x38, 0x9c, 0x78, 0.28)},
		{0.92, hexRGBA(0x38, 0x9c, 0x78, 0.00)},
	}
	enrolledRimStops = []colorStop{
		{0.00, hexRGBA(0x8e, 0xea, 0xc0, 0.88)},
		{0.68, hexRGBA(0x59, 0xd4, 0x9b, 0.00)},
	}
	hoverFillStops = []colorStop{
		{0.00, hexRGBA(0xff, 0xff, 0xff, 0.22)},
		{0.70, hexRGBA(0xff, 0xff, 0xff, 0.00)},
	}
	hoverRimStops = []colorStop{
		{0.00, hexRGBA(0xd8, 0xe6, 0xff, 0.65)},
		{0.65, hexRGBA(0xff, 0xff, 0xff, 0.00)},
	}
)

type fingerVisual struct {
	enrolled bool
	selected bool
	hovered  bool
	glow     float32 // 0..1 flash when newly enrolled
}

type fingerRenderState struct {
	fg       fingerGeom
	vis      fingerVisual
	cosA     float64
	sinA     float64
	haloCY   float64
	haloRX   float64
	haloRY   float64
	haloCol  rgbaF
	hasHalo  bool
	checkCX  float64
	checkCY  float64
	checkSc  float64
	checkW   float64
}

func renderHandImage(w, h int, hand fprint.Hand, states map[fprint.Digit]fingerVisual) image.Image {
	ensureHandSDF()
	if w <= 0 || h <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))

	// Fit handBoxW × handBoxH centered inside w × h preserving aspect ratio.
	scale := math.Min(float64(w)/handBoxW, float64(h)/handBoxH)
	if scale <= 0 {
		return img
	}
	ox := (float64(w) - handBoxW*scale) / 2
	oy := (float64(h) - handBoxH*scale) / 2
	invScale := 1.0 / scale
	aa := math.Max(0.55, 0.85*invScale)

	// Precompute per-finger trig and halo parameters once per frame.
	fstates := make([]fingerRenderState, len(fingerGeoms))
	for i, fg := range fingerGeoms {
		vis := states[fg.digit]
		rad := fg.tipAngle * math.Pi / 180
		fs := fingerRenderState{
			fg:      fg,
			vis:     vis,
			cosA:    math.Cos(-rad),
			sinA:    math.Sin(-rad),
			checkCX: fg.tipCenter.x,
			checkCY: fg.tipCenter.y + 2,
		}
		if vis.selected {
			fs.hasHalo = true
			fs.haloCY = fg.tipCenter.y + 16
			fs.haloRX = 25
			fs.haloRY = 40
			fs.haloCol = hexRGBA(0x6c, 0xae, 0xff, 0.42)
			fs.checkSc = 0.92
			fs.checkW = 2.2
		} else if vis.enrolled {
			fs.hasHalo = true
			fs.haloCY = fg.tipCenter.y + 10
			fs.haloRX = 19
			fs.haloRY = 27
			fs.haloCol = hexRGBA(0x59, 0xd4, 0x9b, 0.22)
			fs.checkSc = 0.88
			fs.checkW = 2.1
		}
		fstates[i] = fs
	}

	mirrored := hand == fprint.Left
	colWhite := hexRGBA(0xff, 0xff, 0xff, 1)
	colCheck := hexRGBA(colOnPrimary.R, colOnPrimary.G, colOnPrimary.B, 1)
	colPad := hexRGBA(colText.R, colText.G, colText.B, 0.06)
	colFlash := hexRGBA(colOK.R, colOK.G, colOK.B, 1)

	for py := 0; py < h; py++ {
		by := (float64(py)+0.5-oy)*invScale - handPadTop
		if by < -handPadTop || by > handDesignH+handPadBot {
			continue
		}
		wristA := 1.0 - smoothstep(220, 282, by)
		if wristA <= 0 {
			continue
		}
		rowOff := py * img.Stride
		for px := 0; px < w; px++ {
			bx := (float64(px)+0.5-ox)*invScale - handPadX
			if bx < -handPadX || bx > handDesignW+handPadX {
				continue
			}
			// Right-hand design coords (dx, dy).
			dx := bx
			if mirrored {
				dx = handDesignW - bx
			}
			dy := by

			var out rgbaF

			// 1. Ambient outer halo behind active / enrolled fingers.
			for i := range fstates {
				fs := &fstates[i]
				if !fs.hasHalo {
					continue
				}
				rx := dx - fs.fg.tipCenter.x
				ry := dy - fs.haloCY
				lx := rx*fs.cosA - ry*fs.sinA
				ly := rx*fs.sinA + ry*fs.cosA
				u := lx / fs.haloRX
				v := ly / fs.haloRY
				r2 := u*u + v*v
				if r2 < 4.5 {
					g := math.Exp(-1.35 * r2)
					c := fs.haloCol
					c.a *= g
					out = blendOver(out, c)
				}
			}

			sdf := sampleHandSDF(dx, dy)

			// 2. Hand silhouette fill + clipped per-finger partial gradient.
			fillA := smoothstep(aa, -aa, sdf)
			if fillA > 0 {
				// Base frosted glass diagonal gradient: (24, 0) -> (204, 290).
				bt := projT(dx, dy, vec2{24, 0}, vec2{204, 290})
				body := sampleStops(glassBaseStops, bt)

				// Finger partial gradient overlay (only inside matching finger).
				for i := range fstates {
					fs := &fstates[i]
					if !pointInPoly(dx, dy, fs.fg.poly) {
						continue
					}
					gt := projT(dx, dy, fs.fg.gradStart, fs.fg.gradEnd)
					switch {
					case fs.vis.selected:
						body = blendOver(body, sampleStops(activeFillStops, gt))
					case fs.vis.enrolled:
						body = blendOver(body, sampleStops(enrolledFillStops, gt))
					case fs.vis.hovered:
						body = blendOver(body, sampleStops(hoverFillStops, gt))
					}
					if fs.vis.glow > 0 && gt >= 0 && gt <= 1 {
						fa := float64(fs.vis.glow) * (1 - smoothstep(0.1, 0.95, gt)) * 0.65
						c := colFlash
						c.a = fa
						body = blendOver(body, c)
					}
					break
				}

				// Soft inner top sheen along interior contour.
				if sdf < 0 && -sdf < 3.4 {
					sheen := (1 - smoothstep(0, 3.2, -sdf)) * 0.10
					c := colWhite
					c.a = sheen
					body = blendOver(body, c)
				}

				body.a *= fillA
				out = blendOver(out, body)
			}

			// 3. Beveled glass outer contour stroke + active/enrolled finger rims.
			if dy < 276 && math.Abs(sdf) < 2.2+aa {
				baseStrokeW := 0.82
				baseStrokeA := 1 - smoothstep(baseStrokeW-aa*0.5, baseStrokeW+aa*0.5, math.Abs(sdf))
				if baseStrokeA > 0 {
					st := sampleStops(glassStrokeStops, dy/handDesignH)
					st.a *= baseStrokeA
					out = blendOver(out, st)
				}

				for i := range fstates {
					fs := &fstates[i]
					if !fs.vis.selected && !fs.vis.enrolled && !fs.vis.hovered {
						continue
					}
					if !pointInPoly(dx, dy, fs.fg.poly) {
						continue
					}
					gt := projT(dx, dy, fs.fg.gradStart, fs.fg.gradEnd)
					var rimW float64
					var rim rgbaF
					switch {
					case fs.vis.selected:
						rimW = 1.30
						rim = sampleStops(activeRimStops, gt)
					case fs.vis.enrolled:
						rimW = 0.85
						rim = sampleStops(enrolledRimStops, gt)
					case fs.vis.hovered:
						rimW = 0.75
						rim = sampleStops(hoverRimStops, gt)
					}
					rimA := 1 - smoothstep(rimW-aa*0.5, rimW+aa*0.5, math.Abs(sdf))
					if rimA > 0 && rim.a > 0 {
						rim.a *= rimA
						out = blendOver(out, rim)
					}
					break
				}
			}

			// 4. Fingertip detail: subtle pad on idle fingers, crisp check on enrolled.
			if fillA > 0 {
				for i := range fstates {
					fs := &fstates[i]
					rx := dx - fs.fg.tipCenter.x
					ry := dy - fs.fg.tipCenter.y
					if rx*rx+ry*ry > 196 {
						continue
					}
					if fs.vis.enrolled {
						cx, cy := fs.checkCX, fs.checkCY
						if fs.vis.selected {
							cd := math.Hypot(dx-cx, dy-cy)
							ba := smoothstep(7.6+aa, 7.6-aa, cd)
							if ba > 0 {
								c := colWhite
								c.a = 0.22 * ba
								out = blendOver(out, c)
							}
						}
						// Un-mirror local x for Left hand so the checkmark reads naturally.
						lx := (dx - cx) / fs.checkSc
						if mirrored {
							lx = -lx
						}
						ly := (dy - cy) / fs.checkSc
						d1 := math.Sqrt(pointSegDist2(lx, ly, -4.2, 0.2, -1.2, 3.2))
						d2 := math.Sqrt(pointSegDist2(lx, ly, -1.2, 3.2, 4.5, -3.0))
						d := math.Min(d1, d2) * fs.checkSc
						hw := fs.checkW * 0.5
						ca := 1 - smoothstep(hw-aa*0.5, hw+aa*0.5, d)
						if ca > 0 {
							c := colCheck
							c.a = ca
							out = blendOver(out, c)
						}
					} else if !fs.vis.selected && !fs.vis.hovered {
						lx := rx*fs.cosA - ry*fs.sinA
						ly := rx*fs.sinA + ry*fs.cosA
						u := lx / (fs.fg.nailRx * 0.68)
						v := ly / (fs.fg.nailRy * 0.52)
						ed := math.Sqrt(u*u + v*v)
						pa := smoothstep(1.0+aa*0.18, 1.0-aa*0.18, ed)
						if pa > 0 {
							c := colPad
							c.a *= pa
							out = blendOver(out, c)
						}
					}
					break
				}
			}

			out.a *= wristA
			if out.a <= 0 {
				continue
			}
			off := rowOff + px*4
			img.Pix[off+0] = uint8(math.Round(clamp01f64(out.r) * 255))
			img.Pix[off+1] = uint8(math.Round(clamp01f64(out.g) * 255))
			img.Pix[off+2] = uint8(math.Round(clamp01f64(out.b) * 255))
			img.Pix[off+3] = uint8(math.Round(clamp01f64(out.a) * 255))
		}
	}
	return img
}

func clamp01f64(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// ------------------------------------------------------------ handView widget

// handView renders one interactive hand (Left or Right) and hit-tests fingers
// against the anatomical silhouette.
type handView struct {
	widget.BaseWidget
	hand       fprint.Hand
	states     map[fprint.Digit]fingerVisual
	glowAnims  map[fprint.Digit]*fyne.Animation
	hovered    *fprint.Digit
	onTap      func(fprint.Finger)
	raster     *canvas.Raster
	lastSize   fyne.Size
}

func newHandView(hand fprint.Hand, onTap func(fprint.Finger)) *handView {
	hv := &handView{
		hand:      hand,
		states:    map[fprint.Digit]fingerVisual{},
		glowAnims: map[fprint.Digit]*fyne.Animation{},
		onTap:     onTap,
	}
	hv.raster = canvas.NewRaster(func(w, h int) image.Image {
		return renderHandImage(w, h, hv.hand, hv.states)
	})
	hv.ExtendBaseWidget(hv)
	return hv
}

func (hv *handView) toDesignCoords(pos fyne.Position) (float64, float64) {
	w := float64(hv.lastSize.Width)
	h := float64(hv.lastSize.Height)
	if w <= 0 || h <= 0 {
		return -999, -999
	}
	scale := math.Min(w/handBoxW, h/handBoxH)
	if scale <= 0 {
		return -999, -999
	}
	ox := (w - handBoxW*scale) / 2
	oy := (h - handBoxH*scale) / 2
	bx := (float64(pos.X)-ox)/scale - handPadX
	by := (float64(pos.Y)-oy)/scale - handPadTop
	if hv.hand == fprint.Left {
		bx = handDesignW - bx
	}
	return bx, by
}

func (hv *handView) Tapped(ev *fyne.PointEvent) {
	dx, dy := hv.toDesignCoords(ev.Position)
	if d, ok := hitTestDigit(dx, dy); ok && hv.onTap != nil {
		hv.onTap(fprint.Finger{Hand: hv.hand, Digit: d})
	}
}

func (hv *handView) MouseIn(ev *desktop.MouseEvent)    { hv.updateHover(ev.Position) }
func (hv *handView) MouseMoved(ev *desktop.MouseEvent) { hv.updateHover(ev.Position) }
func (hv *handView) MouseOut() {
	if hv.hovered != nil {
		st := hv.states[*hv.hovered]
		st.hovered = false
		hv.states[*hv.hovered] = st
		hv.hovered = nil
		hv.Refresh()
	}
}

func (hv *handView) updateHover(pos fyne.Position) {
	dx, dy := hv.toDesignCoords(pos)
	d, ok := hitTestDigit(dx, dy)
	if !ok {
		hv.MouseOut()
		return
	}
	if hv.hovered != nil && *hv.hovered == d {
		return
	}
	if hv.hovered != nil {
		old := hv.states[*hv.hovered]
		old.hovered = false
		hv.states[*hv.hovered] = old
	}
	cur := d
	hv.hovered = &cur
	st := hv.states[d]
	st.hovered = true
	hv.states[d] = st
	hv.Refresh()
}

func (hv *handView) Cursor() desktop.Cursor {
	if hv.hovered != nil {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

func (hv *handView) flash(d fprint.Digit) {
	if a := hv.glowAnims[d]; a != nil {
		a.Stop()
	}
	a := fyne.NewAnimation(900*time.Millisecond, func(p float32) {
		st := hv.states[d]
		st.glow = 1 - p
		hv.states[d] = st
		hv.Refresh()
	})
	hv.glowAnims[d] = a
	a.Start()
}

func (hv *handView) CreateRenderer() fyne.WidgetRenderer {
	return &handViewRenderer{hv: hv, objects: []fyne.CanvasObject{hv.raster}}
}

type handViewRenderer struct {
	hv      *handView
	objects []fyne.CanvasObject
}

func (r *handViewRenderer) Destroy()                     {}
func (r *handViewRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *handViewRenderer) MinSize() fyne.Size           { return fyne.NewSize(160, 180) }
func (r *handViewRenderer) Refresh()                     { r.hv.raster.Refresh() }
func (r *handViewRenderer) Layout(s fyne.Size) {
	r.hv.lastSize = s
	r.hv.raster.Resize(s)
	r.hv.raster.Move(fyne.NewPos(0, 0))
}

// ------------------------------------------------------------------ Hands UI

// Hands shows both hands and lets the user pick a finger.
type Hands struct {
	widget.BaseWidget
	views    map[fprint.Hand]*handView
	labels   map[fprint.Hand]*canvas.Text
	selected *fprint.Finger
	OnSelect func(fprint.Finger)
}

// NewHands creates the picker.
func NewHands() *Hands {
	h := &Hands{
		views:  map[fprint.Hand]*handView{},
		labels: map[fprint.Hand]*canvas.Text{},
	}
	for _, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		h.views[hand] = newHandView(hand, h.tap)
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
		prev := *h.selected
		if v := h.views[prev.Hand]; v != nil {
			st := v.states[prev.Digit]
			st.selected = false
			v.states[prev.Digit] = st
			v.Refresh()
		}
	}
	sel := f
	h.selected = &sel
	if v := h.views[f.Hand]; v != nil {
		st := v.states[f.Digit]
		st.selected = true
		v.states[f.Digit] = st
		v.Refresh()
	}
}

// SetEnrolled updates which fingers are shown as enrolled, flashing new ones.
func (h *Hands) SetEnrolled(fs []fprint.Finger) {
	set := map[fprint.Finger]bool{}
	for _, f := range fs {
		set[f] = true
	}
	for _, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		v := h.views[hand]
		for _, d := range fprint.Digits {
			f := fprint.Finger{Hand: hand, Digit: d}
			st := v.states[d]
			was := st.enrolled
			st.enrolled = set[f]
			v.states[d] = st
			if st.enrolled && !was {
				v.flash(d)
			}
		}
		v.Refresh()
	}
}

func (h *Hands) MinSize() fyne.Size { return fyne.NewSize(430, 310) }

func (h *Hands) CreateRenderer() fyne.WidgetRenderer {
	r := &handsRenderer{h: h}
	for _, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		r.objects = append(r.objects, h.views[hand], h.labels[hand])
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
	const labelH = 26
	// Slight negative gap cancels out the halo padding so the two hands sit
	// naturally close without overlapping.
	scale := minf(s.Width/(handBoxW*1.92), (s.Height-labelH)/handBoxH)
	if scale > 1.35 {
		scale = 1.35
	}
	if scale < 0.45 {
		scale = 0.45
	}
	hw := float32(handBoxW) * scale
	hh := float32(handBoxH) * scale
	gap := -float32(handPadX) * 0.65 * scale
	total := hw*2 + gap
	ox := (s.Width - total) / 2
	oy := (s.Height - (hh + labelH)) / 2
	for i, hand := range []fprint.Hand{fprint.Left, fprint.Right} {
		hx := ox + float32(i)*(hw+gap)
		v := r.h.views[hand]
		v.Move(fyne.NewPos(hx, oy))
		v.Resize(fyne.NewSize(hw, hh))
		lbl := r.h.labels[hand]
		lbl.Move(fyne.NewPos(hx, oy+hh+2))
		lbl.Resize(fyne.NewSize(hw, labelH-2))
	}
}

// blend returns a*t + b*(1-t).
func blend(a, b color.NRGBA, t float32) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(float32(x)*t + float32(y)*(1-t)) }
	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}
