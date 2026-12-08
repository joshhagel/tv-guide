package guide

import (
	"errors"
	"testing"
	"time"
)

func TestNextIntervalEmptyCacheRetriesQuickly(t *testing.T) {
	c := cacheWithState(nil, errors.New("silicondust xmltv: HTTP 403"))
	got := c.nextInterval()
	if got < time.Minute || got > 3*time.Minute {
		t.Fatalf("empty-cache interval = %v, want 1–3m", got)
	}
}

func TestNextIntervalFailureWithStaleUsesShortBackoff(t *testing.T) {
	c := cacheWithState([]byte("<tv/>"), errors.New("hdhr unreachable"))
	got := c.nextInterval()
	if got < 15*time.Minute || got > 30*time.Minute {
		t.Fatalf("stale-failure interval = %v, want 15–30m", got)
	}
}

func TestNextIntervalSuccessUsesJitterWindow(t *testing.T) {
	c := cacheWithState([]byte("<tv/>"), nil)
	got := c.nextInterval()
	if got < 20*time.Hour || got > 28*time.Hour {
		t.Fatalf("success interval = %v, want 20–28h", got)
	}
}

func cacheWithState(data []byte, lastErr error) *Cache {
	c := NewCache("unused", 20*time.Hour, 28*time.Hour, false, nil, nil, nil)
	c.mu.Lock()
	c.data = data
	c.lastErr = lastErr
	c.mu.Unlock()
	return c
}
