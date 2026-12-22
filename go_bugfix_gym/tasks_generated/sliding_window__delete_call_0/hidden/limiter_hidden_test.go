package slidingwindow

import (
	"testing"
	"time"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

var hiddenStart = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func TestHiddenExactWindowBoundaryFreesSlot(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(1, 10*time.Second)
	limiter.Allow(hiddenStart)
	if !limiter.Allow(hiddenStart.Add(10 * time.Second)) {
		t.Fatalf("a request exactly one window later should be allowed")
	}
}

func TestHiddenJustBeforeBoundaryRejected(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(1, 10*time.Second)
	limiter.Allow(hiddenStart)
	if limiter.Allow(hiddenStart.Add(10*time.Second - time.Millisecond)) {
		t.Fatalf("a request 1ms inside the window should be rejected")
	}
}

func TestHiddenRejectedRequestsDoNotCount(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(1, 10*time.Second)
	limiter.Allow(hiddenStart)
	limiter.Allow(hiddenStart.Add(5 * time.Second))
	if !limiter.Allow(hiddenStart.Add(10 * time.Second)) {
		t.Fatalf("the rejected request at +5s must not hold a slot")
	}
}

func TestHiddenWindowSlidesNotResets(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(2, 10*time.Second)
	limiter.Allow(hiddenStart)
	limiter.Allow(hiddenStart.Add(9 * time.Second))
	if !limiter.Allow(hiddenStart.Add(11 * time.Second)) {
		t.Fatalf("at +11s only the +9s request is in the window; one slot is free")
	}
	if limiter.Allow(hiddenStart.Add(12 * time.Second)) {
		t.Fatalf("at +12s the +9s and +11s requests fill the window")
	}
}

func TestHiddenRemainingAtStart(t *testing.T) {
	defer failOnPanic(t)
	if got := New(3, time.Second).Remaining(hiddenStart); got != 3 {
		t.Fatalf("Remaining() = %d, want 3", got)
	}
}

func TestHiddenRemainingAfterRequests(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(3, time.Second)
	limiter.Allow(hiddenStart)
	limiter.Allow(hiddenStart)
	if got := limiter.Remaining(hiddenStart); got != 1 {
		t.Fatalf("Remaining() = %d, want 1", got)
	}
}

func TestHiddenRemainingRecoversAsWindowSlides(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(2, 10*time.Second)
	limiter.Allow(hiddenStart)
	limiter.Allow(hiddenStart.Add(4 * time.Second))
	if got := limiter.Remaining(hiddenStart.Add(12 * time.Second)); got != 1 {
		t.Fatalf("Remaining(+12s) = %d, want 1", got)
	}
}

func TestHiddenRetryAfterZeroWhenAllowed(t *testing.T) {
	defer failOnPanic(t)
	if got := New(1, time.Minute).RetryAfter(hiddenStart); got != 0 {
		t.Fatalf("RetryAfter() = %v, want 0", got)
	}
}

func TestHiddenRetryAfterUntilOldestExpires(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(2, 10*time.Second)
	limiter.Allow(hiddenStart)
	limiter.Allow(hiddenStart.Add(3 * time.Second))
	if got := limiter.RetryAfter(hiddenStart.Add(4 * time.Second)); got != 6*time.Second {
		t.Fatalf("RetryAfter(+4s) = %v, want 6s", got)
	}
}

func TestHiddenZeroLimitRejectsAll(t *testing.T) {
	defer failOnPanic(t)
	if New(0, time.Second).Allow(hiddenStart) {
		t.Fatalf("limit 0 allowed a request")
	}
}

func TestHiddenOldRequestsExpireOneByOne(t *testing.T) {
	defer failOnPanic(t)
	limiter := New(3, 10*time.Second)
	for second := 0; second < 3; second++ {
		limiter.Allow(hiddenStart.Add(time.Duration(second) * time.Second))
	}
	if got := limiter.Remaining(hiddenStart.Add(11 * time.Second)); got != 2 {
		t.Fatalf("Remaining(+11s) = %d, want 2 (requests at 0s and 1s expired)", got)
	}
}
