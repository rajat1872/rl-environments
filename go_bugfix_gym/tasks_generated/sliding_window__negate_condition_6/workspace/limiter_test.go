package slidingwindow

import (
	"testing"
	"time"
)

var startTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestAllowsUpToLimit(t *testing.T) {
	limiter := New(2, time.Minute)
	if !limiter.Allow(startTime) || !limiter.Allow(startTime) {
		t.Fatalf("first two requests should be allowed")
	}
	if limiter.Allow(startTime) {
		t.Fatalf("third request in the same window should be rejected")
	}
}

func TestAllowsAgainAfterLongGap(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.Allow(startTime)
	if !limiter.Allow(startTime.Add(time.Hour)) {
		t.Fatalf("an hour later the window is empty again")
	}
}
