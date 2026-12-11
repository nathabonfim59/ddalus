package fprint

import (
	"context"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func TestFingerRoundTrip(t *testing.T) {
	all := AllFingers()
	if len(all) != 10 {
		t.Fatalf("want 10 fingers, got %d", len(all))
	}
	for _, f := range all {
		got, err := ParseFinger(f.ID())
		if err != nil || got != f {
			t.Fatalf("round trip %v: got %v, %v", f, got, err)
		}
	}
	for _, bad := range []string{"", "any", "right-index", "RIGHT-INDEX-FINGER", "left-thumb\x00"} {
		if _, err := ParseFinger(bad); err == nil {
			t.Errorf("ParseFinger(%q) should fail", bad)
		}
	}
	if (Finger{Hand(7), Digit(9)}).Valid() {
		t.Error("out of range finger reported valid")
	}
	if got := (Finger{Right, Index}).Label(); got != "Right index" {
		t.Errorf("label = %q", got)
	}
}

func TestNormalizeResult(t *testing.T) {
	if NormalizeResult("enroll-stage-passed") != EnrollStagePassed {
		t.Error("known result not passed through")
	}
	if NormalizeResult("<b>evil</b>") != ResultUnknownError {
		t.Error("unknown result must be normalised")
	}
	if !EnrollFingerNotCenter.IsRetry() || EnrollCompleted.IsRetry() {
		t.Error("IsRetry classification wrong")
	}
}

func TestClampStages(t *testing.T) {
	for in, want := range map[int]int{-5: 1, 0: 1, 9: 9, 1 << 30: maxEnrollStages} {
		if got := clampStages(in); got != want {
			t.Errorf("clampStages(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestFingerPresentParsing(t *testing.T) {
	ok := []any{deviceIface, map[string]dbus.Variant{"finger-present": dbus.MakeVariant(true)}, []string{}}
	if p, good := fingerPresent(ok); !good || !p {
		t.Fatal("valid PropertiesChanged not parsed")
	}
	bad := [][]any{
		nil,
		{deviceIface},
		{"other.iface", map[string]dbus.Variant{"finger-present": dbus.MakeVariant(true)}},
		{deviceIface, "not a map"},
		{deviceIface, map[string]dbus.Variant{"finger-present": dbus.MakeVariant("yes")}},
		{42, 42},
	}
	for i, b := range bad {
		if _, good := fingerPresent(b); good {
			t.Errorf("case %d: malformed body accepted", i)
		}
	}
}

// The session must tolerate sends after it has been closed: the dispatcher
// can still hold a pointer to it (regression test for send-on-closed panic).
func TestSessionSendAfterClose(t *testing.T) {
	s := &session{out: make(chan Event, 1), done: make(chan struct{})}
	s.closeOut()
	s.closeOut() // idempotent
	s.send(Event{Kind: EventStatus})
	s.finish()
	s.finish()
}

func TestFakeEnrollFlow(t *testing.T) {
	d := NewFake()
	d.Step = time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	target := Finger{Left, Index}
	ch, err := d.Enroll(ctx, target)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Verify(ctx, nil); err != ErrBusy {
		t.Fatalf("concurrent op: want ErrBusy, got %v", err)
	}
	passed, retries, completed := 0, 0, false
	for e := range ch {
		if e.Kind != EventStatus {
			continue
		}
		switch {
		case e.Result == EnrollStagePassed:
			passed++
		case e.Result.IsRetry():
			retries++
		case e.Result == EnrollCompleted:
			completed = e.Done
		}
	}
	if !completed || passed != d.Stages-1 || retries != 1 {
		t.Fatalf("passed=%d retries=%d completed=%v", passed, retries, completed)
	}
	got, _ := d.ListEnrolled(ctx)
	if len(got) != 2 {
		t.Fatalf("want 2 enrolled, got %v", got)
	}
}

func TestFakeCancelReleases(t *testing.T) {
	d := NewFake()
	d.Step = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := d.Enroll(ctx, Finger{Left, Thumb})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	for range ch {
	}
	if _, err := d.Verify(context.Background(), nil); err == ErrBusy {
		t.Fatal("device still busy after cancel")
	}
}
