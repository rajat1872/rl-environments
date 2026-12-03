package ratelimit

import (
	"testing"
	"time"
)

var startTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestBurstUpToCapacity(t *testing.T) {
	limiter := New(3, 1, startTime)
	for request := 0; request < 3; request++ {
		if !limiter.Allow(startTime) {
			t.Fatalf("request %d should be allowed inside the burst", request)
		}
	}
	if limiter.Allow(startTime) {
		t.Fatalf("4th request at the same instant should be rejected")
	}
}

func TestRefillAfterWholeSeconds(t *testing.T) {
	limiter := New(1, 1, startTime)
	limiter.Allow(startTime)
	if !limiter.Allow(startTime.Add(2 * time.Second)) {
		t.Fatalf("a token should be back after 2s")
	}
}
