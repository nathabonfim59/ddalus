// ddalus-helper is the root half of ddalus. The GUI starts it with
//
//	pkexec /usr/lib/ddalus/ddalus-helper enable|disable <service>
//	pkexec /usr/lib/ddalus/ddalus-helper check   (read-only self-test)
//
// and reads one JSON line from stdout. It refuses to run unless it is root
// and accepts only an allowlisted PAM service name (see helperapi).
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"syscall"

	"github.com/nathabonfim59/ddalus/internal/helper"
	"github.com/nathabonfim59/ddalus/internal/helperapi"
)

func main() {
	syscall.Umask(0o022)
	resp := runMain(os.Args[1:])
	_ = json.NewEncoder(os.Stdout).Encode(resp)
	if !resp.OK {
		os.Exit(1)
	}
}

func runMain(args []string) helperapi.Response {
	if os.Geteuid() != 0 {
		return helperapi.Response{Error: "ddalus-helper must run as root (via pkexec)"}
	}
	if len(args) == 1 && args[0] == string(helperapi.ActionCheck) {
		return helperapi.Response{OK: true}
	}
	if len(args) != 2 {
		return helperapi.Response{Error: fmt.Sprintf("usage: ddalus-helper enable|disable <service> (got %d args)", len(args))}
	}
	return helper.Run(helper.System(), helperapi.Action(args[0]), args[1])
}
