// ddalus is a desktop-agnostic fingerprint manager for Linux.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/nathabonfim59/ddalus/internal/ui"
)

func main() {
	demo := flag.Bool("demo", false, "use a simulated sensor instead of fprintd")
	version := flag.Bool("version", false, "print the version and exit")
	checkHelper := flag.Bool("check-helper", false, "check that the privileged helper can run (asks for authentication, changes nothing)")
	flag.Parse()
	if *version {
		fmt.Println("ddalus", ui.Version)
		return
	}
	if *checkHelper {
		if err := ui.CheckHelper(); err != nil {
			fmt.Fprintln(os.Stderr, "helper check failed:", err)
			os.Exit(1)
		}
		fmt.Println("helper OK: it ran as root and changed nothing")
		return
	}
	if os.Geteuid() == 0 {
		fmt.Fprintln(os.Stderr, "ddalus: don't run the app as root; it asks for permission only when it needs it")
		os.Exit(1)
	}
	ui.Run(ui.Options{Demo: *demo})
}
