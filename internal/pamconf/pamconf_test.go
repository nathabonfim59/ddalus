package pamconf

import (
	"bytes"
	"strings"
	"testing"
)

const archSudo = "#%PAM-1.0\nauth\t\tinclude\t\tsystem-auth\naccount\t\tinclude\t\tsystem-auth\nsession\t\tinclude\t\tsystem-auth\nsession\t\toptional\tpam_systemd.so class=none\n"

const archSystemAuth = `#%PAM-1.0

auth       required                    pam_faillock.so      preauth
-auth      [success=2 default=ignore]  pam_systemd_home.so
auth       [success=1 default=bad]     pam_unix.so          try_first_pass nullok
auth       [default=die]               pam_faillock.so      authfail
`

const swaylock = "#\n# PAM configuration file for the swaylock screen locker.\n#\n\nauth include login\n"

func TestEnableInsertsBeforeFirstAuth(t *testing.T) {
	out, changed, err := Enable([]byte(archSudo), Options{Timeout: 10})
	if err != nil || !changed {
		t.Fatalf("Enable: %v changed=%v", err, changed)
	}
	lines := strings.Split(string(out), "\n")
	if lines[0] != "#%PAM-1.0" || lines[1] != Marker || lines[2] != "auth       sufficient   pam_fprintd.so timeout=10" {
		t.Fatalf("unexpected output:\n%s", out)
	}
	st, _ := Inspect(out)
	if !st.Enabled || !st.FirstAuth || !st.ByDdalus {
		t.Fatalf("status after enable: %v", st)
	}
}

func TestEnableIsIdempotent(t *testing.T) {
	once, _, _ := Enable([]byte(swaylock), Options{})
	twice, changed, err := Enable(once, Options{})
	if err != nil || changed || !bytes.Equal(once, twice) {
		t.Fatalf("second Enable changed file: %v %v", changed, err)
	}
}

func TestDisableRoundTrips(t *testing.T) {
	for name, in := range map[string]string{"sudo": archSudo, "system-auth": archSystemAuth, "swaylock": swaylock} {
		on, _, err := Enable([]byte(in), Options{Timeout: 10})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		off, changed, err := Disable(on)
		if err != nil || !changed {
			t.Fatalf("%s: disable %v %v", name, changed, err)
		}
		if string(off) != in {
			t.Fatalf("%s: round trip mismatch:\n%q\n%q", name, in, off)
		}
	}
}

// Rules a user added by hand (our earlier manual setup) are recognised and
// removable even without the marker.
func TestDetectsManualRule(t *testing.T) {
	manual := "#%PAM-1.0\nauth\t\tsufficient\tpam_fprintd.so timeout=10\nauth\t\tinclude\t\tsystem-auth\n"
	st, err := Inspect([]byte(manual))
	if err != nil || !st.Enabled || !st.FirstAuth || st.ByDdalus {
		t.Fatalf("manual rule status: %v %v", st, err)
	}
	off, changed, _ := Disable([]byte(manual))
	if !changed || strings.Contains(string(off), "fprintd") {
		t.Fatalf("manual rule not removed:\n%s", off)
	}
}

func TestFprintdAfterPassword(t *testing.T) {
	late := "auth include system-auth\nauth sufficient /usr/lib/security/pam_fprintd.so\n"
	st, _ := Inspect([]byte(late))
	if !st.Enabled || st.FirstAuth {
		t.Fatalf("late fprintd: %v", st)
	}
}

func TestBracketControlParsing(t *testing.T) {
	rules, err := Parse([]byte(archSystemAuth))
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 4 {
		t.Fatalf("want 4 rules, got %d", len(rules))
	}
	r := rules[1]
	if !r.Optional || r.Control != "[success=2 default=ignore]" || r.Module != "pam_systemd_home.so" {
		t.Fatalf("bad parse: %+v", r)
	}
	if rules[2].Module != "pam_unix.so" || len(rules[2].Args) != 2 {
		t.Fatalf("bad parse: %+v", rules[2])
	}
}

func TestRefusals(t *testing.T) {
	cases := map[string][]byte{
		"continuation": []byte("auth required pam_unix.so \\\n  nullok\n"),
		"nul":          []byte("auth include system-auth\x00\n"),
		"large":        bytes.Repeat([]byte("# x\n"), MaxSize/4+1),
	}
	for name, in := range cases {
		if _, _, err := Enable(in, Options{}); err == nil {
			t.Errorf("%s: Enable should refuse", name)
		}
		if _, _, err := Disable(in); err == nil {
			t.Errorf("%s: Disable should refuse", name)
		}
	}
	if _, _, err := Enable([]byte("account include system-auth\n"), Options{}); err != ErrNoAuth {
		t.Errorf("no auth: got %v", err)
	}
}

func TestTimeoutClamp(t *testing.T) {
	if got := RuleLine(Options{Timeout: 9999}); !strings.HasSuffix(got, "timeout=120") {
		t.Fatalf("not clamped: %s", got)
	}
	if got := RuleLine(Options{Timeout: -3}); strings.Contains(got, "timeout") {
		t.Fatalf("negative timeout emitted: %s", got)
	}
}

func TestDiff(t *testing.T) {
	on, _, _ := Enable([]byte(archSudo), Options{})
	d := Diff([]byte(archSudo), on)
	if strings.Count(d, "\n+ ") != 2 || strings.Contains(d, "\n- ") {
		t.Fatalf("diff:\n%s", d)
	}
}

// FuzzRoundTrip checks that Enable never panics and that Disable(Enable(x))
// restores any input that had no fingerprint rule to begin with.
func FuzzRoundTrip(f *testing.F) {
	for _, s := range []string{archSudo, archSystemAuth, swaylock, "", "auth", "auth [", "auth [x] y"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		st, err := Inspect(in)
		if err != nil || st.Enabled || bytes.Contains(in, []byte(Marker)) {
			return
		}
		if len(in) > 0 && in[len(in)-1] != '\n' {
			return // Enable normalises the trailing newline
		}
		on, changed, err := Enable(in, Options{Timeout: 5})
		if err != nil || !changed {
			return
		}
		off, _, err := Disable(on)
		if err != nil {
			t.Fatalf("Disable failed on Enable output: %v", err)
		}
		if !bytes.Equal(off, in) {
			t.Fatalf("round trip mismatch:\n%q\n%q", in, off)
		}
	})
}
