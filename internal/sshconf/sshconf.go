// Package sshconf adds 1Password's SSH agent to ~/.ssh/config so key use is
// approved with system authentication (your fingerprint).
package sshconf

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
)

// Block is prepended to ~/.ssh/config. "Host *" at the top makes the agent
// the default for every host; ssh uses the first value it finds, so hosts
// below keep all their other settings.
const Block = "# Added by ddalus: use 1Password's SSH agent (approve key use with your fingerprint).\n" +
	"Host *\n" +
	"    IdentityAgent ~/.1password/agent.sock\n\n"

const maxSize = 256 << 10

// Configured reports whether content already points at 1Password's agent.
func Configured(content []byte) bool {
	return bytes.Contains(content, []byte(".1password/agent.sock"))
}

// Configure returns content with Block prepended, unless already configured.
func Configure(content []byte) ([]byte, bool) {
	if Configured(content) {
		return content, false
	}
	out := make([]byte, 0, len(Block)+len(content))
	out = append(out, Block...)
	out = append(out, content...)
	return out, true
}

// Result describes what Apply did.
type Result struct {
	Changed bool
	Backup  string
}

// Apply edits the ssh config at path (normally ~/.ssh/config).
func Apply(path string) (Result, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return Result{}, fmt.Errorf("%s is a symlink (managed by a dotfiles tool?); add the lines to its source instead", path)
		}
		if !fi.Mode().IsRegular() {
			return Result{}, fmt.Errorf("%s is not a regular file", path)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return Result{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Result{}, err
	}

	current, existed, err := read(path)
	if err != nil {
		return Result{}, err
	}
	next, changed := Configure(current)
	if !changed {
		return Result{}, nil
	}
	var res Result
	res.Changed = true
	if existed {
		res.Backup = path + ".ddalus-" + strconv.FormatInt(time.Now().Unix(), 10) + ".bak"
		if err := writeNew(res.Backup, current); err != nil {
			return Result{}, fmt.Errorf("backup: %w", err)
		}
	}
	return res, atomicWrite(path, next)
}

func read(path string) ([]byte, bool, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if err != nil {
		return nil, true, err
	}
	if len(data) > maxSize {
		return nil, true, errors.New("ssh config is unexpectedly large; not editing it")
	}
	return data, true, nil
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func atomicWrite(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".ddalus-ssh-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(name)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	ok = true
	return nil
}
