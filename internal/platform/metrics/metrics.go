package metrics

import (
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

const recentLimit = 2048

// Snapshot is a point-in-time view of request metrics.
type Snapshot struct {
	RequestTotal  uint64  `json:"requestTotal"`
	ErrorTotal    uint64  `json:"errorTotal"`
	ErrorRate     float64 `json:"errorRate"`
	AvgLatencyMs  float64 `json:"avgLatencyMs"`
	P95LatencyMs  float64 `json:"p95LatencyMs"`
	UptimeSeconds int64   `json:"uptimeSeconds"`
}

// Collector keeps in-process request counters and recent latencies.
type Collector struct {
	startedAt time.Time
	requests  atomic.Uint64
	errors    atomic.Uint64
	totalNs   atomic.Uint64

	mu      sync.Mutex
	recent  []int64
	nextIdx int
	filled  bool
}

func NewCollector() *Collector {
	return &Collector{
		startedAt: time.Now(),
		recent:    make([]int64, recentLimit),
	}
}

func (c *Collector) Observe(duration time.Duration, failed bool) {
	if c == nil {
		return
	}
	c.requests.Add(1)
	c.totalNs.Add(uint64(duration.Nanoseconds()))
	if failed {
		c.errors.Add(1)
	}
	ms := duration.Milliseconds()
	c.mu.Lock()
	c.recent[c.nextIdx] = ms
	c.nextIdx++
	if c.nextIdx >= len(c.recent) {
		c.nextIdx = 0
		c.filled = true
	}
	c.mu.Unlock()
}

func (c *Collector) Snapshot() Snapshot {
	if c == nil {
		return Snapshot{}
	}
	total := c.requests.Load()
	errors := c.errors.Load()
	avg := 0.0
	if total > 0 {
		avg = float64(c.totalNs.Load()) / float64(total) / 1e6
	}
	rate := 0.0
	if total > 0 {
		rate = float64(errors) / float64(total)
	}
	return Snapshot{
		RequestTotal:  total,
		ErrorTotal:    errors,
		ErrorRate:     rate,
		AvgLatencyMs:  avg,
		P95LatencyMs:  c.p95(),
		UptimeSeconds: int64(time.Since(c.startedAt).Seconds()),
	}
}

func (c *Collector) p95() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.nextIdx
	if c.filled {
		n = len(c.recent)
	}
	if n == 0 {
		return 0
	}
	values := make([]int64, n)
	copy(values, c.recent[:n])
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	idx := int(float64(n-1) * 0.95)
	return float64(values[idx])
}
