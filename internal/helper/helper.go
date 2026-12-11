// Package helper implements the privileged half of ddalus: enabling or
// disabling pam_fprintd for one allowlisted PAM service. It runs as root
// via pkexec, so it is deliberately small and paranoid:
//
//   - the only input is an action and an allowlisted service name;
//   - files are opened with O_NOFOLLOW and must be regular files;
//   - every change is backed up first (0600, root-only directory);
//   - writes go to a temp file in the same directory, are fsynced, then
//     atomically renamed over the target, and the result is re-verified.
package helper

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/nathabonfim59/ddalus/internal/helperapi"
	"github.com/nathabonfim59/ddalus/internal/pamconf"
)

// Config holds the filesystem locations; tests point them at temp dirs.
type Config struct {
	EtcDir, VendorDir, BackupDir string
	// ModuleInstalled reports whether pam_fprintd.so is present.
	ModuleInstalled func() bool
	// Chown sets root ownership; nil skips it (tests run unprivileged).
	Chown func(path string) error
	Now   func() time.Time
}

// System returns the real configuration.
func System() Config {
	return Config{
		EtcDir:          helperapi.EtcDir,
		VendorDir:       helperapi.VendorDir,
		BackupDir:       helperapi.BackupDir,
		ModuleInstalled: helperapi.FprintdModuleInstalled,
		Chown:           func(p string) error { return os.Lchown(p, 0, 0) },
		Now:             time.Now,
	}
}

// Run performs action on the named service.
func Run(cfg Config, action helperapi.Action, name string) helperapi.Response {
	resp, err := run(cfg, action, name)
	if err != nil {
		return helperapi.Response{OK: false, Error: err.Error()}
	}
	resp.OK = true
	return resp
}

func run(cfg Config, action helperapi.Action, name string) (helperapi.Response, error) {
	svc, ok := helperapi.Lookup(name)
	if !ok {
		return helperapi.Response{}, fmt.Errorf("service %q is not one ddalus manages", name)
	}
	if action != helperapi.ActionEnable && action != helperapi.ActionDisable {
		return helperapi.Response{}, fmt.Errorf("unknown action %q", action)
	}
	if action == helperapi.ActionEnable && (cfg.ModuleInstalled == nil || !cfg.ModuleInstalled()) {
		return helperapi.Response{}, errors.New("pam_fprintd.so is not installed; install fprintd first")
	}

	etcPath := filepath.Join(cfg.EtcDir, svc.Name)
	vendorPath := filepath.Join(cfg.VendorDir, svc.Name)

	current, etcExists, err := readRegular(etcPath)
	if err != nil {
		return helperapi.Response{}, err
	}
	vendor, vendorExists, err := readRegular(vendorPath)
	if err != nil {
		return helperapi.Response{}, err
	}
	if !etcExists {
		if !vendorExists {
			return helperapi.Response{}, fmt.Errorf("%s is not installed on this system", svc.Name)
		}
		current = vendor
	}

	var next []byte
	var changed bool
	switch action {
	case helperapi.ActionEnable:
		next, changed, err = pamconf.Enable(current, pamconf.Options{Timeout: svc.Timeout})
	case helperapi.ActionDisable:
		next, changed, err = pamconf.Disable(current)
	}
	if err != nil {
		return helperapi.Response{}, err
	}
	if !changed {
		return helperapi.Response{Changed: false}, nil
	}

	var resp helperapi.Response
	resp.Changed = true
	if etcExists {
		if resp.Backup, err = backup(cfg, svc.Name, current); err != nil {
			return helperapi.Response{}, err
		}
	}

	// Disabling a file that only differs from the vendor copy by our rule:
	// drop the override so future distribution updates apply again.
	if action == helperapi.ActionDisable && etcExists && vendorExists && bytes.Equal(next, vendor) {
		if err := os.Remove(etcPath); err != nil {
			return helperapi.Response{}, fmt.Errorf("remove override: %w", err)
		}
		resp.Removed = true
		return resp, syncDir(cfg.EtcDir)
	}

	if err := atomicWrite(cfg, etcPath, next); err != nil {
		return helperapi.Response{}, err
	}
	if err := verify(etcPath, action); err != nil {
		return helperapi.Response{}, err
	}
	return resp, nil
}

// readRegular reads path without following symlinks. A missing file is not
// an error (exists=false); anything that is not a regular file is.
func readRegular(path string) (data []byte, exists bool, err error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, true, fmt.Errorf("%s is a symlink; refusing to edit it", path)
		}
		return nil, true, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, true, err
	}
	if !fi.Mode().IsRegular() {
		return nil, true, fmt.Errorf("%s is not a regular file", path)
	}
	data, err = io.ReadAll(io.LimitReader(f, pamconf.MaxSize+1))
	if err != nil {
		return nil, true, err
	}
	if len(data) > pamconf.MaxSize {
		return nil, true, pamconf.ErrTooLarge
	}
	return data, true, nil
}

func backup(cfg Config, name string, data []byte) (string, error) {
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}
	fi, err := os.Lstat(cfg.BackupDir)
	if err != nil {
		return "", err
	}
	if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%s is not a directory", cfg.BackupDir)
	}
	if err := os.Chmod(cfg.BackupDir, 0o700); err != nil {
		return "", err
	}
	now := time.Now
	if cfg.Now != nil {
		now = cfg.Now
	}
	path := filepath.Join(cfg.BackupDir, name+"."+strconv.FormatInt(now().UnixNano(), 10)+".bak")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return "", fmt.Errorf("create backup: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return "", err
	}
	return path, f.Close()
}

func atomicWrite(cfg Config, path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".ddalus-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if cfg.Chown != nil {
		if err := cfg.Chown(tmpName); err != nil {
			return err
		}
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func verify(path string, action helperapi.Action) error {
	data, _, err := readRegular(path)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	st, err := pamconf.Inspect(data)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	want := action == helperapi.ActionEnable
	if st.Enabled != want {
		return fmt.Errorf("verify: %s does not have the expected fingerprint state", path)
	}
	return nil
}
