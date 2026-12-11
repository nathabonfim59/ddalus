package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/nathabonfim59/ddalus/internal/helperapi"
)

// SystemHelperPath is where native packages install the helper; its polkit
// policy names this exact path.
const SystemHelperPath = "/usr/lib/ddalus/ddalus-helper"

// findHelper locates ddalus-helper: the system copy first, then one next
// to the running executable (development builds and the AppImage).
func findHelper() (string, error) {
	cands := []string{SystemHelperPath}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		dir := filepath.Dir(exe)
		cands = append(cands,
			filepath.Join(dir, "ddalus-helper"),
			filepath.Join(dir, "..", "lib", "ddalus", "ddalus-helper"))
	}
	for _, c := range cands {
		if fi, err := os.Stat(c); err == nil && fi.Mode().IsRegular() && fi.Mode()&0o111 != 0 {
			return c, nil
		}
	}
	return "", errors.New("ddalus-helper was not found next to ddalus or in /usr/lib/ddalus")
}

// CheckHelper runs the helper's read-only self-test through pkexec.
func CheckHelper() error {
	_, err := runHelper(context.Background(), helperapi.ActionCheck, "")
	return err
}

// ErrAuthCancelled means the user dismissed the authentication dialog.
var ErrAuthCancelled = errors.New("authentication was cancelled")

// runHelper asks pkexec to run the helper for one allowlisted service.
func runHelper(ctx context.Context, action helperapi.Action, service string) (helperapi.Response, error) {
	args := []string{string(action)}
	if action != helperapi.ActionCheck {
		if _, ok := helperapi.Lookup(service); !ok {
			return helperapi.Response{}, fmt.Errorf("unknown service %q", service)
		}
		args = append(args, service)
	}
	path, err := findHelper()
	if err != nil {
		return helperapi.Response{}, err
	}
	// Only the root-owned system copy is run in place (its polkit policy
	// names that path). Any other copy (AppImage, dev build) is sealed in
	// memory first so nothing can change it before root executes it.
	if path != SystemHelperPath {
		sealed, release, err := sealedCopy(path)
		if err != nil {
			return helperapi.Response{}, fmt.Errorf("prepare helper: %w", err)
		}
		defer release()
		path = sealed
	}
	pkexec, err := exec.LookPath("pkexec")
	if err != nil {
		return helperapi.Response{}, errors.New("pkexec is not installed (it comes with polkit)")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, pkexec, append([]string{path}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedBuffer{buf: &stdout, max: 4096}
	cmd.Stderr = &limitedBuffer{buf: &stderr, max: 4096}
	runErr := cmd.Run()
	var ee *exec.ExitError
	if errors.As(runErr, &ee) {
		switch ee.ExitCode() {
		case 126:
			return helperapi.Response{}, ErrAuthCancelled
		case 127:
			return helperapi.Response{}, errors.New("not authorized (is a polkit agent running?)")
		}
	}
	resp, decErr := helperapi.DecodeResponse(&stdout)
	if decErr != nil {
		if runErr != nil {
			return helperapi.Response{}, fmt.Errorf("helper failed: %v %s", runErr, bytes.TrimSpace(stderr.Bytes()))
		}
		return helperapi.Response{}, decErr
	}
	if !resp.OK {
		return resp, errors.New(resp.Error)
	}
	return resp, nil
}

// limitedBuffer stops collecting after max bytes so a misbehaving child
// cannot grow our memory without bound.
type limitedBuffer struct {
	buf *bytes.Buffer
	max int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if room := l.max - l.buf.Len(); room > 0 {
		if len(p) > room {
			l.buf.Write(p[:room])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}
