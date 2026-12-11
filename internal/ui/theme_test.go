package ui

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// over composites c (possibly translucent) onto an opaque background.
func over(c color.Color, bg color.NRGBA) color.NRGBA {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	a := float64(n.A) / 255
	mix := func(f, b uint8) uint8 { return uint8(math.Round(float64(f)*a + float64(b)*(1-a))) }
	return color.NRGBA{mix(n.R, bg.R), mix(n.G, bg.G), mix(n.B, bg.B), 0xff}
}

func luminance(c color.NRGBA) float64 {
	ch := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

func contrast(a, b color.NRGBA) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Every foreground/background pair the theme produces must meet WCAG AA
// (4.5:1) for normal text. Regression: the focus colour used to be the
// solid accent, making focused selects light-on-light.
func TestThemeContrast(t *testing.T) {
	th := ddalusTheme{}
	c := func(n string) color.Color { return th.Color(themeName(n), theme.VariantDark) }
	bg := over(c(string(theme.ColorNameBackground)), colBackground)
	fg := over(c(string(theme.ColorNameForeground)), bg)

	cases := []struct {
		name   string
		fg, bg color.NRGBA
	}{
		{"text on background", fg, bg},
		{"text on sidebar", fg, colSidebar},
		{"text on surface", fg, colSurface},
		{"text on focused input", fg, over(c(string(theme.ColorNameFocus)), colSurface)},
		{"text on hovered input", fg, over(c(string(theme.ColorNameHover)), colSurface)},
		{"text on selection", fg, over(c(string(theme.ColorNameSelection)), bg)},
		{"text on active nav row", fg, over(colRowActive, colSidebar)},
		{"muted text on active nav row", colTextMuted, over(colRowActive, colSidebar)},
		{"muted text on hovered nav row", colTextMuted, over(colRowHover, colSidebar)},
		{"text on button", fg, over(c(string(theme.ColorNameButton)), bg)},
		{"on-primary text on primary", over(c(string(theme.ColorNameForegroundOnPrimary)), bg), over(c(string(theme.ColorNamePrimary)), bg)},
		{"muted text on surface", colTextMuted, colSurface},
		{"muted text on sidebar", colTextMuted, colSidebar},
		{"accent on background", colAccent, bg},
		{"accent on surface", colAccent, colSurface},
		{"ok on surface", colOK, colSurface},
		{"warn on surface", colWarn, colSurface},
		{"error on surface", colError, colSurface},
	}
	for _, tc := range cases {
		if r := contrast(tc.fg, tc.bg); r < 4.5 {
			t.Errorf("%s: contrast %.2f:1 is below 4.5:1", tc.name, r)
		}
	}
}

// Non-text UI parts need 3:1 against what they touch (WCAG 1.4.11).
func TestComponentContrast(t *testing.T) {
	cases := []struct {
		name   string
		fg, bg color.NRGBA
	}{
		{"unset finger outline on palm", colControlEdge, colSurface},
		{"unset finger outline on page", colControlEdge, colBackground},
		{"enrolled finger on palm", blend(colAccent, colSurfaceHi, 0.72), colSurface},
		{"muted icon on sidebar", colTextMuted, colSidebar},
		{"chevron on surface", colTextMuted, colSurface},
	}
	for _, tc := range cases {
		if r := contrast(tc.fg, tc.bg); r < 3 {
			t.Errorf("%s: contrast %.2f:1 is below 3:1", tc.name, r)
		}
	}
}

func themeName(s string) fyne.ThemeColorName { return fyne.ThemeColorName(s) }
