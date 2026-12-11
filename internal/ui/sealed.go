package ui

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// maxHelperSize bounds how much we load into memory (the helper is ~4 MB).
const maxHelperSize = 64 << 20

// sealedCopy loads the helper at path into an anonymous in-memory file and
// seals it against any further change, returning a path root can execute
// (/proc/<our pid>/fd/<n>) and a func that releases it.
//
// Why: when ddalus runs from an AppImage the helper lives on a FUSE mount
// that root cannot read, and copying it to a temp file would let any
// process running as the user swap the file between the copy and pkexec,
// turning the user's password prompt into root for that process. A sealed
// memfd cannot be modified by anyone once sealed, so the bytes pkexec runs
// are exactly the bytes we loaded.
func sealedCopy(path string) (string, func(), error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxHelperSize+1))
	if err != nil {
		return "", nil, err
	}
	if len(data) > maxHelperSize {
		return "", nil, errors.New("helper binary is unexpectedly large")
	}

	flags := unix.MFD_CLOEXEC | unix.MFD_ALLOW_SEALING
	fd, err := unix.MemfdCreate("ddalus-helper", flags|unix.MFD_EXEC)
	if errors.Is(err, unix.EINVAL) {
		// Kernels before 6.3 don't know MFD_EXEC; memfds are executable there.
		fd, err = unix.MemfdCreate("ddalus-helper", flags)
	}
	if err != nil {
		return "", nil, fmt.Errorf("memfd_create: %w", err)
	}
	ok := false
	defer func() {
		if !ok {
			unix.Close(fd)
		}
	}()
	for off := 0; off < len(data); {
		n, err := unix.Write(fd, data[off:])
		if err != nil {
			return "", nil, fmt.Errorf("write helper: %w", err)
		}
		off += n
	}
	if err := unix.Fchmod(fd, 0o555); err != nil {
		return "", nil, err
	}
	seals := unix.F_SEAL_SHRINK | unix.F_SEAL_GROW | unix.F_SEAL_WRITE | unix.F_SEAL_SEAL
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_ADD_SEALS, seals); err != nil {
		return "", nil, fmt.Errorf("seal helper: %w", err)
	}
	got, err := unix.FcntlInt(uintptr(fd), unix.F_GET_SEALS, 0)
	if err != nil || got&seals != seals {
		return "", nil, errors.New("could not verify helper seals")
	}
	ok = true
	return fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), fd), func() { unix.Close(fd) }, nil
}
