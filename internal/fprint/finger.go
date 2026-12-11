// Package fprint is a small, pure-Go client for the fprintd D-Bus API
// (net.reactivated.Fprint). It never links against libfprint: all device
// access goes through the fprintd system daemon, which enforces polkit
// authorization on every privileged call.
package fprint

import "fmt"

// Hand is the left or right hand.
type Hand int

const (
	Left Hand = iota
	Right
)

func (h Hand) String() string {
	if h == Left {
		return "Left"
	}
	return "Right"
}

// Digit is a finger position on a hand, ordered thumb → little finger.
type Digit int

const (
	Thumb Digit = iota
	Index
	Middle
	Ring
	Little
)

// Digits lists every digit in anatomical order.
var Digits = [...]Digit{Thumb, Index, Middle, Ring, Little}

func (d Digit) String() string {
	switch d {
	case Thumb:
		return "Thumb"
	case Index:
		return "Index"
	case Middle:
		return "Middle"
	case Ring:
		return "Ring"
	case Little:
		return "Little"
	}
	return "Unknown"
}

// Finger identifies one of the ten fingers fprintd knows about.
type Finger struct {
	Hand  Hand
	Digit Digit
}

// fingerNames are the exact identifiers fprintd uses on the wire.
var fingerNames = map[Finger]string{
	{Left, Thumb}:   "left-thumb",
	{Left, Index}:   "left-index-finger",
	{Left, Middle}:  "left-middle-finger",
	{Left, Ring}:    "left-ring-finger",
	{Left, Little}:  "left-little-finger",
	{Right, Thumb}:  "right-thumb",
	{Right, Index}:  "right-index-finger",
	{Right, Middle}: "right-middle-finger",
	{Right, Ring}:   "right-ring-finger",
	{Right, Little}: "right-little-finger",
}

var fingersByName = func() map[string]Finger {
	m := make(map[string]Finger, len(fingerNames))
	for f, n := range fingerNames {
		m[n] = f
	}
	return m
}()

// Valid reports whether f is one of the ten known fingers.
func (f Finger) Valid() bool {
	_, ok := fingerNames[f]
	return ok
}

// ID returns the fprintd identifier, e.g. "right-index-finger".
func (f Finger) ID() string { return fingerNames[f] }

// Label returns a human label, e.g. "Right index".
func (f Finger) Label() string {
	if !f.Valid() {
		return "Unknown finger"
	}
	if f.Digit == Thumb {
		return f.Hand.String() + " thumb"
	}
	return f.Hand.String() + " " + lower(f.Digit.String())
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// ParseFinger converts an fprintd identifier back into a Finger. Unknown
// identifiers (including fprintd's "any") are rejected so that untrusted
// strings from the bus never index into UI state.
func ParseFinger(id string) (Finger, error) {
	f, ok := fingersByName[id]
	if !ok {
		return Finger{}, fmt.Errorf("fprint: unknown finger %q", id)
	}
	return f, nil
}

// AllFingers returns the ten fingers, left hand first.
func AllFingers() []Finger {
	out := make([]Finger, 0, 10)
	for _, h := range []Hand{Left, Right} {
		for _, d := range Digits {
			out = append(out, Finger{h, d})
		}
	}
	return out
}
