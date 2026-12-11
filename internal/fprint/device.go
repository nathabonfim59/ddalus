package fprint

import (
	"context"
	"errors"
)

// Result is a status string emitted by fprintd's EnrollStatus/VerifyStatus
// signals. Only the values below are passed through; anything else is
// normalised to ResultUnknownError so the UI never renders bus-supplied text.
type Result string

const (
	EnrollCompleted        Result = "enroll-completed"
	EnrollFailed           Result = "enroll-failed"
	EnrollStagePassed      Result = "enroll-stage-passed"
	EnrollRetryScan        Result = "enroll-retry-scan"
	EnrollSwipeTooShort    Result = "enroll-swipe-too-short"
	EnrollFingerNotCenter  Result = "enroll-finger-not-centered"
	EnrollRemoveAndRetry   Result = "enroll-remove-and-retry"
	EnrollDataFull         Result = "enroll-data-full"
	EnrollDisconnected     Result = "enroll-disconnected"
	EnrollDuplicate        Result = "enroll-duplicate"
	EnrollUnknownError     Result = "enroll-unknown-error"
	VerifyMatch            Result = "verify-match"
	VerifyNoMatch          Result = "verify-no-match"
	VerifyRetryScan        Result = "verify-retry-scan"
	VerifySwipeTooShort    Result = "verify-swipe-too-short"
	VerifyFingerNotCenter  Result = "verify-finger-not-centered"
	VerifyRemoveAndRetry   Result = "verify-remove-and-retry"
	VerifyDisconnected     Result = "verify-disconnected"
	VerifyUnknownError     Result = "verify-unknown-error"
	ResultUnknownError     Result = "unknown-error"
)

var knownResults = map[Result]bool{
	EnrollCompleted: true, EnrollFailed: true, EnrollStagePassed: true,
	EnrollRetryScan: true, EnrollSwipeTooShort: true, EnrollFingerNotCenter: true,
	EnrollRemoveAndRetry: true, EnrollDataFull: true, EnrollDisconnected: true,
	EnrollDuplicate: true, EnrollUnknownError: true,
	VerifyMatch: true, VerifyNoMatch: true, VerifyRetryScan: true,
	VerifySwipeTooShort: true, VerifyFingerNotCenter: true,
	VerifyRemoveAndRetry: true, VerifyDisconnected: true, VerifyUnknownError: true,
}

// NormalizeResult maps an arbitrary bus string onto a known Result.
func NormalizeResult(s string) Result {
	r := Result(s)
	if knownResults[r] {
		return r
	}
	return ResultUnknownError
}

// IsRetry reports whether r asks the user to scan again without failing.
func (r Result) IsRetry() bool {
	switch r {
	case EnrollRetryScan, EnrollSwipeTooShort, EnrollFingerNotCenter, EnrollRemoveAndRetry,
		VerifyRetryScan, VerifySwipeTooShort, VerifyFingerNotCenter, VerifyRemoveAndRetry:
		return true
	}
	return false
}

// EventKind distinguishes status results from finger presence changes.
type EventKind int

const (
	EventStatus EventKind = iota
	EventFingerPresent
)

// Event is delivered on the channel returned by Enroll and Verify.
type Event struct {
	Kind    EventKind
	Result  Result // EventStatus only
	Done    bool   // EventStatus only: the operation has finished
	Present bool   // EventFingerPresent only
}

// Info describes the sensor.
type Info struct {
	Name         string
	EnrollStages int
	ScanType     string // "press" or "swipe"
}

// Device is the subset of fprintd that ddalus uses. Enroll and Verify
// return a channel that is closed once the operation finishes or ctx is
// cancelled; in both cases the device has been stopped and released.
type Device interface {
	Info() Info
	ListEnrolled(ctx context.Context) ([]Finger, error)
	Enroll(ctx context.Context, f Finger) (<-chan Event, error)
	// Verify checks one finger, or any enrolled finger when f is nil.
	Verify(ctx context.Context, f *Finger) (<-chan Event, error)
	Delete(ctx context.Context, f Finger) error
	Close() error
}

var (
	// ErrNoDevice means fprintd is reachable but has no sensor.
	ErrNoDevice = errors.New("no fingerprint sensor found")
	// ErrDaemon means fprintd itself is not reachable.
	ErrDaemon = errors.New("fprintd is not available")
	// ErrBusy means another ddalus operation is already running.
	ErrBusy = errors.New("the sensor is busy with another operation")
	// ErrInUse means another program (sudo, a lock screen…) holds the sensor.
	ErrInUse = errors.New("the sensor is in use by another program")
	// ErrPermission means polkit refused the request.
	ErrPermission = errors.New("permission denied by the system")
)

// maxEnrollStages caps the stage count we trust from the bus; real sensors
// report 5–20. It keeps a bogus value from driving huge UI allocations.
const maxEnrollStages = 64

func clampStages(n int) int {
	if n < 1 {
		return 1
	}
	if n > maxEnrollStages {
		return maxEnrollStages
	}
	return n
}
