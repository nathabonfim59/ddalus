package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Palette inspired by MuseScore 4's warm, approachable dark charcoal surfaces:
// clear surface elevation layers, one friendly cerulean accent, and calm
// semantic colours that all pass WCAG AA (4.5:1) contrast checks.
var (
	colSidebar     = color.NRGBA{0x18, 0x1b, 0x22, 0xff}
	colBackground  = color.NRGBA{0x1f, 0x23, 0x2b, 0xff}
	colSurface     = color.NRGBA{0x27, 0x2c, 0x36, 0xff}
	colSurfaceHi   = color.NRGBA{0x31, 0x37, 0x45, 0xff}
	colSurfaceSub  = color.NRGBA{0x23, 0x27, 0x30, 0xff}
	colOutline     = color.NRGBA{0x38, 0x3f, 0x4f, 0xff}
	colRidgeDim    = color.NRGBA{0x3d, 0x45, 0x57, 0xff}
	colText        = color.NRGBA{0xf0, 0xf2, 0xf7, 0xff}
	colTextMuted   = color.NRGBA{0xa4, 0xad, 0xc2, 0xff}
	colOnPrimary   = color.NRGBA{0x13, 0x17, 0x1f, 0xff}
	colAccent      = color.NRGBA{0x6c, 0xae, 0xff, 0xff}
	colAccentSoft  = color.NRGBA{0x6c, 0xae, 0xff, 0x2e}
	colAccentFocus = color.NRGBA{0x6c, 0xae, 0xff, 0x26}
	// colControlEdge outlines controls whose fill alone does not stand out
	// (unset fingers): at least 3:1 against both the palm and the page.
	colControlEdge = color.NRGBA{0x7a, 0x84, 0x9a, 0xff}
	// colRowActive / colRowHover are the neutral fills for the selected and
	// hovered sidebar row. Hierarchy comes from contrast, not hue.
	colRowActive = color.NRGBA{0xff, 0xff, 0xff, 0x12}
	colRowHover  = color.NRGBA{0xff, 0xff, 0xff, 0x0a}
	colOK        = color.NRGBA{0x59, 0xd4, 0x9b, 0xff}
	colWarn      = color.NRGBA{0xf6, 0xbf, 0x5d, 0xff}
	colError     = color.NRGBA{0xff, 0x82, 0x8e, 0xff}
)

// Radius scale. Every rounded shape uses one of these (chips and status
// dots are full pills).
const (
	radiusSmall   = 6  // progress dots, tiny marks
	radiusControl = 8  // buttons, inputs, sidebar rows
	radiusCard    = 12 // cards and banners
)

// Type scale, one step between levels.
const (
	textPageTitle = 22 // page and enroll titles
	textLive      = 17 // live sensor feedback under the fingerprint
	textCardTitle = 15 // card titles
	textBody      = 14 // body (theme default)
	textSmall     = 13 // disclosures, secondary rows
	textMeta      = 12 // chips, legends, status lines
	textOverline  = 11 // uppercase section labels
)

type ddalusTheme struct{}

var _ fyne.Theme = ddalusTheme{}

func (ddalusTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return colBackground
	case theme.ColorNameForeground:
		return colText
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return colAccent
	case theme.ColorNameFocus:
		// Fyne fills focused selects/entries with this colour, under normal
		// foreground text, so it must stay a translucent tint (like Fyne's
		// default theme), never the solid accent.
		return colAccentFocus
	case theme.ColorNameButton:
		return colSurfaceHi
	case theme.ColorNameInputBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return colSurface
	case theme.ColorNameHover:
		return color.NRGBA{0xff, 0xff, 0xff, 0x0f}
	case theme.ColorNamePressed:
		return color.NRGBA{0xff, 0xff, 0xff, 0x1c}
	case theme.ColorNameSelection:
		return colAccentSoft
	case theme.ColorNameSeparator, theme.ColorNameInputBorder:
		return colOutline
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return colTextMuted
	case theme.ColorNameSuccess:
		return colOK
	case theme.ColorNameWarning:
		return colWarn
	case theme.ColorNameError:
		return colError
	case theme.ColorNameForegroundOnPrimary:
		return colOnPrimary
	case theme.ColorNameHeaderBackground:
		return colSidebar
	}
	return theme.DefaultTheme().Color(n, theme.VariantDark)
}

func (ddalusTheme) Font(s fyne.TextStyle) fyne.Resource     { return theme.DefaultTheme().Font(s) }
func (ddalusTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

func (ddalusTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return radiusControl
	case theme.SizeNamePadding:
		return 7
	case theme.SizeNameInnerPadding:
		return 10
	case theme.SizeNameText:
		return 14
	}
	return theme.DefaultTheme().Size(n)
}
