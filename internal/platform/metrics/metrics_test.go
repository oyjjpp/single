package metrics

import (
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	c := NewCollector()
	c.Observe(10*time.Millisecond, false)
	c.Observe(30*time.Millisecond, true)
	snap := c.Snapshot()
	if snap.RequestTotal != 2 || snap.ErrorTotal != 1 {
		t.Fatalf("unexpected counters: %+v", snap)
	}
	if snap.ErrorRate != 0.5 {
		t.Fatalf("error rate = %v", snap.ErrorRate)
	}
	if snap.P95LatencyMs < 10 {
		t.Fatalf("p95 = %v", snap.P95LatencyMs)
	}
}
