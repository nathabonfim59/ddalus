package fprint

import (
	"context"
	"sync"
	"time"
)

// FakeDevice simulates a press-type sensor. It is used by `ddalus --demo`
// and by tests, so the UI can be exercised without touching hardware.
type FakeDevice struct {
	Stages int
	// Step is the delay between simulated touches.
	Step time.Duration
	// Script, when set, is the sequence of enroll results to emit; it
	// defaults to a run with one retry in the middle.
	Script []Result

	mu       sync.Mutex
	enrolled map[Finger]bool
	busy     bool
}

// NewFake returns a fake device with right index already enrolled.
func NewFake() *FakeDevice {
	return &FakeDevice{
		Stages:   9,
		Step:     900 * time.Millisecond,
		enrolled: map[Finger]bool{{Right, Index}: true},
	}
}

func (f *FakeDevice) Info() Info {
	return Info{Name: "Demo sensor (simulated)", EnrollStages: clampStages(f.Stages), ScanType: "press"}
}

func (f *FakeDevice) ListEnrolled(ctx context.Context) ([]Finger, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Finger
	for _, fg := range AllFingers() {
		if f.enrolled[fg] {
			out = append(out, fg)
		}
	}
	return out, nil
}

func (f *FakeDevice) Delete(ctx context.Context, fg Finger) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.enrolled, fg)
	return nil
}

func (f *FakeDevice) acquire() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.busy {
		return false
	}
	f.busy = true
	return true
}

func (f *FakeDevice) releaseBusy() {
	f.mu.Lock()
	f.busy = false
	f.mu.Unlock()
}

func (f *FakeDevice) script() []Result {
	if len(f.Script) > 0 {
		return f.Script
	}
	n := clampStages(f.Stages)
	out := make([]Result, 0, n+1)
	for i := 0; i < n-1; i++ {
		if i == n/2 {
			out = append(out, EnrollFingerNotCenter)
		}
		out = append(out, EnrollStagePassed)
	}
	return append(out, EnrollCompleted)
}

func (f *FakeDevice) Enroll(ctx context.Context, fg Finger) (<-chan Event, error) {
	if !fg.Valid() {
		return nil, ErrNoDevice
	}
	if !f.acquire() {
		return nil, ErrBusy
	}
	out := make(chan Event, 8)
	steps := f.script()
	go func() {
		defer close(out)
		defer f.releaseBusy()
		for _, r := range steps {
			if !f.touch(ctx, out) {
				return
			}
			done := r == EnrollCompleted || r == EnrollFailed
			if !emit(ctx, out, Event{Kind: EventStatus, Result: r, Done: done}) {
				return
			}
			if r == EnrollCompleted {
				f.mu.Lock()
				f.enrolled[fg] = true
				f.mu.Unlock()
			}
			if done {
				return
			}
		}
	}()
	return out, nil
}

func (f *FakeDevice) Verify(ctx context.Context, fg *Finger) (<-chan Event, error) {
	if !f.acquire() {
		return nil, ErrBusy
	}
	out := make(chan Event, 8)
	go func() {
		defer close(out)
		defer f.releaseBusy()
		if !f.touch(ctx, out) {
			return
		}
		res := VerifyNoMatch
		f.mu.Lock()
		if fg == nil && len(f.enrolled) > 0 || fg != nil && f.enrolled[*fg] {
			res = VerifyMatch
		}
		f.mu.Unlock()
		emit(ctx, out, Event{Kind: EventStatus, Result: res, Done: true})
	}()
	return out, nil
}

// touch simulates a finger landing on and leaving the sensor.
func (f *FakeDevice) touch(ctx context.Context, out chan<- Event) bool {
	if !sleep(ctx, f.Step) || !emit(ctx, out, Event{Kind: EventFingerPresent, Present: true}) {
		return false
	}
	if !sleep(ctx, f.Step/3) {
		return false
	}
	return emit(ctx, out, Event{Kind: EventFingerPresent, Present: false})
}

func (f *FakeDevice) Close() error { return nil }

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func emit(ctx context.Context, out chan<- Event, e Event) bool {
	select {
	case <-ctx.Done():
		return false
	case out <- e:
		return true
	}
}
