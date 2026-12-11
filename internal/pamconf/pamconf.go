// Package pamconf inspects and edits PAM service files to add or remove
// fingerprint authentication (pam_fprintd). It is pure: callers supply and
// receive file contents, so every transformation is unit-tested and the
// privileged helper only performs I/O.
//
// Safety rules:
//   - files using backslash line continuations are refused (we would have
//     to reason about joined lines; better to leave them to a human);
//   - files with NUL bytes or larger than MaxSize are refused;
//   - Enable inserts exactly two lines (a marker comment and the auth line)
//     directly before the first auth rule, so the password stack below is
//     untouched and still works as a fallback;
//   - Disable removes every auth rule that loads pam_fprintd plus our
//     marker comments, and nothing else.
package pamconf

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// MaxSize bounds the PAM files we are willing to parse (real ones are <2 KiB).
const MaxSize = 64 << 10

// Marker is the comment line ddalus writes above its rule.
const Marker = "# Added by ddalus: fingerprint authentication. Remove this line and the next to undo."

var (
	ErrTooLarge     = errors.New("pamconf: file is too large")
	ErrBinary       = errors.New("pamconf: file contains NUL bytes")
	ErrContinuation = errors.New("pamconf: file uses line continuations; edit it by hand")
	ErrNoAuth       = errors.New("pamconf: file has no auth rules to insert before")
)

// Rule is one parsed, non-comment PAM line.
type Rule struct {
	Line     int    // zero-based line index
	Type     string // auth, account, password, session (without a leading '-')
	Optional bool   // the type had a leading '-' (ignore if module is missing)
	Control  string // e.g. "sufficient" or "[success=1 default=ignore]"
	Module   string // e.g. "pam_unix.so" or "system-auth" for include/substack
	Args     []string
}

// IsFprintd reports whether the rule loads pam_fprintd.
func (r Rule) IsFprintd() bool {
	m := r.Module
	if i := strings.LastIndexByte(m, '/'); i >= 0 {
		m = m[i+1:]
	}
	return m == "pam_fprintd.so"
}

func check(content []byte) error {
	if len(content) > MaxSize {
		return ErrTooLarge
	}
	if bytes.IndexByte(content, 0) >= 0 {
		return ErrBinary
	}
	for _, l := range splitLines(string(content)) {
		if strings.HasSuffix(strings.TrimRight(l, " \t\r"), `\`) {
			return ErrContinuation
		}
	}
	return nil
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// Parse returns the rules in content.
func Parse(content []byte) ([]Rule, error) {
	if err := check(content); err != nil {
		return nil, err
	}
	var rules []Rule
	for i, l := range splitLines(string(content)) {
		if r, ok := parseLine(l); ok {
			r.Line = i
			rules = append(rules, r)
		}
	}
	return rules, nil
}

func parseLine(l string) (Rule, bool) {
	if i := strings.IndexByte(l, '#'); i >= 0 {
		l = l[:i]
	}
	l = strings.TrimSpace(l)
	if l == "" {
		return Rule{}, false
	}
	typ, rest := cut(l)
	r := Rule{Type: typ}
	if strings.HasPrefix(r.Type, "-") {
		r.Optional = true
		r.Type = r.Type[1:]
	}
	rest = strings.TrimSpace(rest)
	if strings.HasPrefix(rest, "[") {
		end := strings.IndexByte(rest, ']')
		if end < 0 {
			return Rule{}, false // malformed; treat as opaque
		}
		r.Control = rest[:end+1]
		rest = strings.TrimSpace(rest[end+1:])
	} else {
		r.Control, rest = cut(rest)
	}
	r.Module, rest = cut(strings.TrimSpace(rest))
	r.Args = strings.Fields(rest)
	if r.Type == "" || r.Control == "" || r.Module == "" {
		return Rule{}, false
	}
	return r, true
}

func cut(s string) (string, string) {
	i := strings.IndexAny(s, " \t")
	if i < 0 {
		return s, ""
	}
	return s[:i], s[i:]
}

// Status describes fingerprint configuration in a PAM file.
type Status struct {
	Enabled bool // an auth rule loads pam_fprintd
	// FirstAuth reports whether the fprintd rule comes before every other
	// auth rule (otherwise the password prompt appears first).
	FirstAuth bool
	ByDdalus  bool // our marker comment is present
}

// Inspect reports the fingerprint status of content.
func Inspect(content []byte) (Status, error) {
	rules, err := Parse(content)
	if err != nil {
		return Status{}, err
	}
	var st Status
	seenOtherAuth := false
	for _, r := range rules {
		if r.Type != "auth" {
			continue
		}
		if r.IsFprintd() {
			if !st.Enabled {
				st.FirstAuth = !seenOtherAuth
			}
			st.Enabled = true
		} else {
			seenOtherAuth = true
		}
	}
	for _, l := range splitLines(string(content)) {
		if strings.TrimSpace(l) == Marker {
			st.ByDdalus = true
		}
	}
	return st, nil
}

// Options configures the inserted rule.
type Options struct {
	// Timeout in seconds before falling back to the password (0 = module
	// default of 30s). Clamped to 1..120.
	Timeout int
}

// RuleLine renders the auth line Enable inserts.
func RuleLine(o Options) string {
	line := "auth       sufficient   pam_fprintd.so"
	if o.Timeout > 0 {
		t := o.Timeout
		if t > 120 {
			t = 120
		}
		line += " timeout=" + strconv.Itoa(t)
	}
	return line
}

// Enable returns content with a pam_fprintd rule inserted before the first
// auth rule. If fingerprint auth is already enabled it returns content
// unchanged and changed=false.
func Enable(content []byte, o Options) (out []byte, changed bool, err error) {
	st, err := Inspect(content)
	if err != nil {
		return nil, false, err
	}
	if st.Enabled {
		return content, false, nil
	}
	rules, _ := Parse(content)
	first := -1
	for _, r := range rules {
		if r.Type == "auth" {
			first = r.Line
			break
		}
	}
	if first < 0 {
		return nil, false, ErrNoAuth
	}
	lines := splitLines(string(content))
	res := make([]string, 0, len(lines)+2)
	res = append(res, lines[:first]...)
	res = append(res, Marker, RuleLine(o))
	res = append(res, lines[first:]...)
	return []byte(strings.Join(res, "\n") + "\n"), true, nil
}

// Disable removes every pam_fprintd auth rule and ddalus marker comment.
func Disable(content []byte) (out []byte, changed bool, err error) {
	if err := check(content); err != nil {
		return nil, false, err
	}
	lines := splitLines(string(content))
	res := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.TrimSpace(l) == Marker {
			changed = true
			continue
		}
		if r, ok := parseLine(l); ok && r.Type == "auth" && r.IsFprintd() {
			changed = true
			continue
		}
		res = append(res, l)
	}
	if !changed {
		return content, false, nil
	}
	return []byte(strings.Join(res, "\n") + "\n"), true, nil
}

// Diff renders a minimal line diff (only additions/removals; PAM edits made
// here never reorder lines) for showing the user before applying.
func Diff(before, after []byte) string {
	a, b := splitLines(string(before)), splitLines(string(after))
	var sb strings.Builder
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			sb.WriteString("  " + a[i] + "\n")
			i++
			j++
		case j < len(b) && (i >= len(a) || !contains(a[i:], b[j])):
			sb.WriteString("+ " + b[j] + "\n")
			j++
		default:
			sb.WriteString("- " + a[i] + "\n")
			i++
		}
	}
	return sb.String()
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// String implements fmt.Stringer for debugging.
func (s Status) String() string {
	return fmt.Sprintf("enabled=%v first=%v ddalus=%v", s.Enabled, s.FirstAuth, s.ByDdalus)
}
