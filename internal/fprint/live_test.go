package fprint

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveReadOnly talks to the real fprintd without claiming the sensor.
// Run with DDALUS_LIVE=1.
func TestLiveReadOnly(t *testing.T) {
	if os.Getenv("DDALUS_LIVE") != "1" {
		t.Skip("set DDALUS_LIVE=1 to query the real fprintd")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	d, err := Open(ctx)
	// The app cancels its startup context right after Open; the
	// connection must survive that (regression: "connection closed by user").
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	fs, err := d.ListEnrolled(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("info=%+v enrolled=%v", d.Info(), fs)
}
