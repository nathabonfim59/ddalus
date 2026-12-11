// ddalus-shots renders the app's screens to PNG files without opening a
// window (Fyne software renderer + simulated sensor).
//
//	go run ./cmd/ddalus-shots -out docs/screenshots
package main

import (
	"flag"
	"fmt"
	"os"

	"fyne.io/fyne/v2"

	"github.com/nathabonfim59/ddalus/internal/ui"
)

func main() {
	out := flag.String("out", "docs/screenshots", "directory to write PNGs into")
	height := flag.Float64("height", float64(ui.ShotSize.Height), "window height; raise it to see below the fold of scrolling pages")
	flag.Parse()
	ui.ShotSize = fyne.NewSize(ui.ShotSize.Width, float32(*height))
	files, err := ui.RenderScreenshots(*out)
	for _, f := range files {
		fmt.Println("rendered", f)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ddalus-shots:", err)
		os.Exit(1)
	}
}
