package breaker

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

var hiddenStart = time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

func failures(breaker *Breaker, count int, at time.Time) {
	for failure := 0; failure < count; failure++ {
		breaker.RecordFailure(at)
	}
}

func TestHiddenStartsClosed(t *testing.T) {
	defer failOnPanic(t)
	if got := New(3, time.Second).State(); got != Closed {
		t.Fatalf("State() = %v, want closed", got)
	}
}

func TestHiddenStaysClosedBelowThreshold(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(3, time.Second)
	failures(breaker, 2, hiddenStart)
	if breaker.State() != Closed || !breaker.Allow(hiddenStart) {
		t.Fatalf("2 of 3 failures should not open the breaker (state %v)", breaker.State())
	}
}

func TestHiddenOpensExactlyAtThreshold(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(3, time.Second)
	failures(breaker, 3, hiddenStart)
	if breaker.State() != Open {
		t.Fatalf("State() = %v after 3 of 3 failures, want open", breaker.State())
	}
}

func TestHiddenSuccessResetsFailureCount(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(3, time.Second)
	failures(breaker, 2, hiddenStart)
	breaker.RecordSuccess()
	failures(breaker, 2, hiddenStart)
	if breaker.State() != Closed {
		t.Fatalf("failures are not consecutive across a success; state %v", breaker.State())
	}
}

func TestHiddenThresholdOneOpensOnFirstFailure(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(1, time.Second)
	breaker.RecordFailure(hiddenStart)
	if breaker.State() != Open {
		t.Fatalf("State() = %v, want open", breaker.State())
	}
}

func TestHiddenStillOpenJustBeforeCooldown(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(1, 30*time.Second)
	breaker.RecordFailure(hiddenStart)
	if breaker.Allow(hiddenStart.Add(30*time.Second - time.Nanosecond)) {
		t.Fatalf("call allowed before the cooldown ended")
	}
}

func TestHiddenHalfOpenExactlyAtCooldown(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(1, 30*time.Second)
	breaker.RecordFailure(hiddenStart)
	if !breaker.Allow(hiddenStart.Add(30*time.Second)) || breaker.State() != HalfOpen {
		t.Fatalf("at the cooldown one trial call should go through (state %v)", breaker.State())
	}
}

func TestHiddenHalfOpenAllowsOnlyOneTrial(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(1, time.Second)
	breaker.RecordFailure(hiddenStart)
	later := hiddenStart.Add(time.Minute)
	breaker.Allow(later)
	if breaker.Allow(later) {
		t.Fatalf("a second call went through while the trial was out")
	}
}

func TestHiddenTrialSuccessCloses(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(1, time.Second)
	breaker.RecordFailure(hiddenStart)
	breaker.Allow(hiddenStart.Add(time.Minute))
	breaker.RecordSuccess()
	if breaker.State() != Closed || !breaker.Allow(hiddenStart.Add(time.Minute)) {
		t.Fatalf("a successful trial should close the breaker (state %v)", breaker.State())
	}
}

func TestHiddenTrialFailureReopensImmediately(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(5, time.Second)
	failures(breaker, 5, hiddenStart)
	trialTime := hiddenStart.Add(time.Minute)
	breaker.Allow(trialTime)
	breaker.RecordFailure(trialTime)
	if breaker.State() != Open {
		t.Fatalf("one failed trial should reopen, even with threshold 5 (state %v)", breaker.State())
	}
}

func TestHiddenReopenStartsNewCooldown(t *testing.T) {
	defer failOnPanic(t)
	breaker := New(1, 10*time.Second)
	breaker.RecordFailure(hiddenStart)
	trialTime := hiddenStart.Add(20 * time.Second)
	breaker.Allow(trialTime)
	breaker.RecordFailure(trialTime)
	if breaker.Allow(trialTime.Add(5 * time.Second)) {
		t.Fatalf("cooldown must restart from the failed trial")
	}
}

func TestHiddenStateStrings(t *testing.T) {
	defer failOnPanic(t)
	if Closed.String() != "closed" || Open.String() != "open" || HalfOpen.String() != "half-open" {
		t.Fatalf("got %q %q %q", Closed, Open, HalfOpen)
	}
}
