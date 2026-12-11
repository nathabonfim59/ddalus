package fprint

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	busName      = "net.reactivated.Fprint"
	managerPath  = dbus.ObjectPath("/net/reactivated/Fprint/Manager")
	managerIface = "net.reactivated.Fprint.Manager"
	deviceIface  = "net.reactivated.Fprint.Device"
	propsIface   = "org.freedesktop.DBus.Properties"

	errPrefix = "net.reactivated.Fprint.Error."
)

// callTimeout bounds every synchronous bus call so a wedged daemon can never
// freeze the UI.
const callTimeout = 15 * time.Second

// DBusDevice talks to fprintd over a private system-bus connection.
type DBusDevice struct {
	conn *dbus.Conn
	obj  dbus.BusObject
	path dbus.ObjectPath
	info Info

	sigCh chan *dbus.Signal

	mu     sync.Mutex
	active *session // the running enroll/verify, if any
	closed bool
}

type session struct {
	signal string // "EnrollStatus" or "VerifyStatus"
	out    chan Event
	done   chan struct{} // closed when the device reports Done
	once   sync.Once

	// outMu guards out against a send racing with its close: the
	// dispatcher may still hold a pointer to a session that is ending.
	outMu     sync.Mutex
	outClosed bool
}

func (s *session) finish() { s.once.Do(func() { close(s.done) }) }

// Open connects to fprintd and selects the default sensor.
func Open(ctx context.Context) (*DBusDevice, error) {
	// Do NOT pass dbus.WithContext(ctx): godbus closes the connection when
	// that context ends, and ctx here only bounds the opening handshake.
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDaemon, err)
	}
	d, err := openOn(ctx, conn)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return d, nil
}

func openOn(ctx context.Context, conn *dbus.Conn) (*DBusDevice, error) {
	var path dbus.ObjectPath
	mgr := conn.Object(busName, managerPath)
	if err := call(ctx, mgr, managerIface+".GetDefaultDevice").Store(&path); err != nil {
		if dbusErrName(err) == errPrefix+"NoSuchDevice" {
			return nil, ErrNoDevice
		}
		return nil, fmt.Errorf("%w: %v", ErrDaemon, err)
	}
	if !path.IsValid() {
		return nil, ErrNoDevice
	}

	d := &DBusDevice{
		conn:  conn,
		obj:   conn.Object(busName, path),
		path:  path,
		sigCh: make(chan *dbus.Signal, 32),
	}
	d.info = Info{
		Name:         d.stringProp("name", "Fingerprint sensor"),
		EnrollStages: clampStages(d.intProp("num-enroll-stages", 5)),
		ScanType:     d.stringProp("scan-type", "press"),
	}
	if d.info.ScanType != "swipe" {
		d.info.ScanType = "press"
	}

	for _, member := range []string{"EnrollStatus", "VerifyStatus"} {
		if err := conn.AddMatchSignalContext(ctx,
			dbus.WithMatchObjectPath(path),
			dbus.WithMatchInterface(deviceIface),
			dbus.WithMatchMember(member)); err != nil {
			return nil, fmt.Errorf("fprint: subscribe %s: %w", member, err)
		}
	}
	if err := conn.AddMatchSignalContext(ctx,
		dbus.WithMatchObjectPath(path),
		dbus.WithMatchInterface(propsIface),
		dbus.WithMatchMember("PropertiesChanged")); err != nil {
		return nil, fmt.Errorf("fprint: subscribe properties: %w", err)
	}
	conn.Signal(d.sigCh)
	go d.dispatch()
	return d, nil
}

func call(ctx context.Context, obj dbus.BusObject, method string, args ...any) *dbus.Call {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return obj.CallWithContext(ctx, method, 0, args...)
}

func (d *DBusDevice) stringProp(name, def string) string {
	v, err := d.obj.GetProperty(deviceIface + "." + name)
	if err != nil {
		return def
	}
	s, ok := v.Value().(string)
	if !ok || s == "" || len(s) > 256 {
		return def
	}
	return s
}

func (d *DBusDevice) intProp(name string, def int) int {
	v, err := d.obj.GetProperty(deviceIface + "." + name)
	if err != nil {
		return def
	}
	n, ok := v.Value().(int32)
	if !ok {
		return def
	}
	return int(n)
}

// Info returns the sensor description captured at Open.
func (d *DBusDevice) Info() Info { return d.info }

// dispatch routes bus signals to the active session. It owns sigCh and
// exits when the connection is closed (godbus closes the channel).
func (d *DBusDevice) dispatch() {
	for sig := range d.sigCh {
		if sig == nil || sig.Path != d.path {
			continue
		}
		d.mu.Lock()
		s := d.active
		d.mu.Unlock()
		if s == nil {
			continue
		}
		switch sig.Name {
		case deviceIface + "." + s.signal:
			if len(sig.Body) != 2 {
				continue
			}
			res, ok1 := sig.Body[0].(string)
			done, ok2 := sig.Body[1].(bool)
			if !ok1 || !ok2 {
				continue
			}
			s.send(Event{Kind: EventStatus, Result: NormalizeResult(res), Done: done})
			if done {
				s.finish()
			}
		case propsIface + ".PropertiesChanged":
			if present, ok := fingerPresent(sig.Body); ok {
				s.send(Event{Kind: EventFingerPresent, Present: present})
			}
		}
	}
}

// send never blocks the dispatcher: if the UI has fallen behind by more
// than the buffer, presence updates are dropped (status events are tiny in
// number — at most one per touch — so the buffer always fits them).
func (s *session) send(e Event) {
	s.outMu.Lock()
	defer s.outMu.Unlock()
	if s.outClosed {
		return
	}
	select {
	case s.out <- e:
	default:
	}
}

func (s *session) closeOut() {
	s.outMu.Lock()
	defer s.outMu.Unlock()
	if !s.outClosed {
		s.outClosed = true
		close(s.out)
	}
}

func fingerPresent(body []any) (bool, bool) {
	if len(body) < 2 {
		return false, false
	}
	if iface, ok := body[0].(string); !ok || iface != deviceIface {
		return false, false
	}
	changed, ok := body[1].(map[string]dbus.Variant)
	if !ok {
		return false, false
	}
	v, ok := changed["finger-present"]
	if !ok {
		return false, false
	}
	b, ok := v.Value().(bool)
	return b, ok
}

// ListEnrolled returns the current user's enrolled fingers.
func (d *DBusDevice) ListEnrolled(ctx context.Context) ([]Finger, error) {
	var names []string
	err := call(ctx, d.obj, deviceIface+".ListEnrolledFingers", "").Store(&names)
	if err != nil {
		if dbusErrName(err) == errPrefix+"NoEnrolledPrints" {
			return nil, nil
		}
		return nil, mapErr(err)
	}
	if len(names) > 32 {
		names = names[:32]
	}
	out := make([]Finger, 0, len(names))
	seen := map[Finger]bool{}
	for _, n := range names {
		f, err := ParseFinger(n)
		if err != nil || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	return out, nil
}

// Delete removes one enrolled finger.
func (d *DBusDevice) Delete(ctx context.Context, f Finger) error {
	if !f.Valid() {
		return fmt.Errorf("fprint: invalid finger")
	}
	release, err := d.claim(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := call(ctx, d.obj, deviceIface+".DeleteEnrolledFinger", f.ID()).Err; err != nil {
		return mapErr(err)
	}
	return nil
}

// Enroll claims the sensor and starts enrolling f.
func (d *DBusDevice) Enroll(ctx context.Context, f Finger) (<-chan Event, error) {
	if !f.Valid() {
		return nil, fmt.Errorf("fprint: invalid finger")
	}
	return d.run(ctx, "EnrollStatus", "EnrollStart", "EnrollStop", f.ID())
}

// Verify claims the sensor and checks f, or any enrolled finger if f is nil.
func (d *DBusDevice) Verify(ctx context.Context, f *Finger) (<-chan Event, error) {
	id := "any"
	if f != nil {
		if !f.Valid() {
			return nil, fmt.Errorf("fprint: invalid finger")
		}
		id = f.ID()
	}
	return d.run(ctx, "VerifyStatus", "VerifyStart", "VerifyStop", id)
}

func (d *DBusDevice) run(ctx context.Context, signal, start, stop, arg string) (<-chan Event, error) {
	s := &session{signal: signal, out: make(chan Event, 32), done: make(chan struct{})}

	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil, ErrDaemon
	}
	if d.active != nil {
		d.mu.Unlock()
		return nil, ErrBusy
	}
	d.active = s
	d.mu.Unlock()

	clearActive := func() {
		d.mu.Lock()
		if d.active == s {
			d.active = nil
		}
		d.mu.Unlock()
	}

	release, err := d.claim(ctx)
	if err != nil {
		clearActive()
		return nil, err
	}
	if err := call(ctx, d.obj, deviceIface+"."+start, arg).Err; err != nil {
		release()
		clearActive()
		return nil, mapErr(err)
	}

	go func() {
		select {
		case <-ctx.Done():
		case <-s.done:
		}
		// Stop and release on a fresh context: the caller's may be cancelled,
		// and leaving the sensor claimed would block sudo and the lock screen.
		bg, cancel := context.WithTimeout(context.Background(), callTimeout)
		_ = call(bg, d.obj, deviceIface+"."+stop).Err
		cancel()
		release()
		clearActive()
		s.closeOut()
	}()
	return s.out, nil
}

// claim takes the sensor for the calling user and returns its release func.
func (d *DBusDevice) claim(ctx context.Context) (func(), error) {
	if err := call(ctx, d.obj, deviceIface+".Claim", "").Err; err != nil {
		return nil, mapErr(err)
	}
	return func() {
		bg, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		_ = call(bg, d.obj, deviceIface+".Release").Err
	}, nil
}

// Close drops the bus connection. Any running operation is stopped first.
func (d *DBusDevice) Close() error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil
	}
	d.closed = true
	s := d.active
	d.mu.Unlock()
	if s != nil {
		s.finish()
		// Give the stop/release goroutine a moment to talk to the daemon.
		select {
		case <-waitClosed(s.out):
		case <-time.After(3 * time.Second):
		}
	}
	return d.conn.Close()
}

func waitClosed(ch <-chan Event) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		for range ch {
		}
		close(done)
	}()
	return done
}

func dbusErrName(err error) string {
	var de dbus.Error
	if errors.As(err, &de) {
		return de.Name
	}
	var dp *dbus.Error
	if errors.As(err, &dp) && dp != nil {
		return dp.Name
	}
	return ""
}

func mapErr(err error) error {
	switch dbusErrName(err) {
	case errPrefix + "AlreadyInUse":
		return ErrInUse
	case errPrefix + "PermissionDenied":
		return ErrPermission
	case errPrefix + "NoSuchDevice":
		return ErrNoDevice
	case errPrefix + "PrintsNotDeleted":
		return fmt.Errorf("the sensor could not delete that fingerprint")
	case errPrefix + "Internal":
		return fmt.Errorf("fprintd reported an internal error")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: timed out", ErrDaemon)
	}
	return err
}
