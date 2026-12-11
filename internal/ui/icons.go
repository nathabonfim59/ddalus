package ui

import (
	"fmt"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
)

// Line icons drawn for ddalus on a 24×24 grid with one stroke weight
// (1.75), round caps and joins. Each is coloured when it is requested, so
// the same glyph can be muted at rest and full foreground when active.
var iconPaths = map[string]string{
	"fingerprint": `<path d="M4.5 15V12a7.5 7.5 0 0 1 15 0v2"/><path d="M8.5 20.5c-.4-1.2-.5-2.4-.5-3.5V12a4 4 0 0 1 8 0v1"/><path d="M12 12v4.5c0 1.5.4 3 1 4"/><path d="M16 17v3"/>`,
	"scan":        `<path d="M4 8V6a2 2 0 0 1 2-2h2"/><path d="M16 4h2a2 2 0 0 1 2 2v2"/><path d="M20 16v2a2 2 0 0 1-2 2h-2"/><path d="M8 20H6a2 2 0 0 1-2-2v-2"/><circle cx="12" cy="12" r="3"/>`,
	"lock":        `<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/><path d="M12 15v2"/>`,
	"key":         `<circle cx="8" cy="15" r="4"/><path d="M10.9 12.1 19 4"/><path d="M16 7l3 3"/><path d="M14 9l2 2"/>`,
	"info":        `<circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 7.8v.4"/>`,
	"check":       `<path d="M5 12.5 9.5 17 19 7"/>`,
	"chevron-r":   `<path d="M9 6l6 6-6 6"/>`,
	"chevron-d":   `<path d="M6 9l6 6 6-6"/>`,
	"refresh":     `<path d="M20 11a8 8 0 1 0-2.3 5.7"/><path d="M20 4v7h-7"/>`,
}

var (
	iconMu    sync.Mutex
	iconCache = map[string]fyne.Resource{}
)

// icon returns the named line icon stroked in c.
func icon(name string, c color.NRGBA) fyne.Resource {
	key := fmt.Sprintf("%s-%02x%02x%02x%02x", name, c.R, c.G, c.B, c.A)
	iconMu.Lock()
	defer iconMu.Unlock()
	if r, ok := iconCache[key]; ok {
		return r
	}
	paths, ok := iconPaths[name]
	if !ok {
		panic("ui: unknown icon " + name)
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#%02x%02x%02x" stroke-opacity="%.3f" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">%s</svg>`,
		c.R, c.G, c.B, float64(c.A)/255, paths)
	r := fyne.NewStaticResource("ddalus-icon-"+key+".svg", []byte(svg))
	iconCache[key] = r
	return r
}
