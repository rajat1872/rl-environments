package ratelimit

import (
	"testing"
	"time"
)

var hiddenStart = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

// Ten calls 500ms apart at 2 tokens/sec must each earn a full token.
// With whole-second truncation every refill rounds down to 0.
func TestHiddenSubSecondRefill(t *testing.T) {
	limiter := New(1, 2, hiddenStart)
	limiter.Allow(hiddenStart)
	for step := 1; step <= 10; step++ {
		now := hiddenStart.Add(time.Duration(step) * 500 * time.Millisecond)
		if !limiter.Allow(now) {
			t.Fatalf("step %d: request at +%dms should be allowed", step, step*500)
		}
	}
}

// Many tiny gaps must add up: 4 gaps of 300ms at 1 token/sec = 1.2 tokens.
func TestHiddenFractionalTokensAccumulate(t *testing.T) {
	limiter := New(1, 1, hiddenStart)
	limiter.Allow(hiddenStart)
	allowed := false
	for step := 1; step <= 4; step++ {
		allowed = limiter.Allow(hiddenStart.Add(time.Duration(step) * 300 * time.Millisecond))
		if step < 4 && allowed {
			t.Fatalf("step %d: only %.1f tokens earned, should reject", step, 0.3*float64(step))
		}
	}
	if !allowed {
		t.Fatalf("after 1.2s of gaps a token must be available")
	}
}

// The cap still holds after a long idle period.
func TestHiddenCapAfterIdle(t *testing.T) {
	limiter := New(2, 5, hiddenStart)
	later := hiddenStart.Add(time.Hour)
	allowedCount := 0
	for request := 0; request < 5; request++ {
		if limiter.Allow(later) {
			allowedCount++
		}
	}
	if allowedCount != 2 {
		t.Fatalf("allowed %d requests after idle, want capacity 2", allowedCount)
	}
}

// 8 tokens/sec with calls exactly 1/8 s apart: every call earns exactly one
// token. Rounding elapsed time down to 100ms earns only 0.8 each time.
// (1/8 is exact in binary, so correct float math can't land on 0.9999.)
// (Added after the Day 5 audit.)
func TestHiddenEighthSecondGaps(t *testing.T) {
	limiter := New(1, 8, hiddenStart)
	limiter.Allow(hiddenStart)
	for step := 1; step <= 8; step++ {
		now := hiddenStart.Add(time.Duration(step) * 125 * time.Millisecond)
		if !limiter.Allow(now) {
			t.Fatalf("step %d: 125ms at 8 tokens/s earns a full token", step)
		}
	}
}
