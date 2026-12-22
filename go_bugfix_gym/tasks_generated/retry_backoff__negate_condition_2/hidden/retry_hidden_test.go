package retry

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

var errFlaky = errors.New("flaky")

// recorder is a fake sleep that remembers every wait.
type recorder struct{ waits []time.Duration }

func (fake *recorder) sleep(wait time.Duration) { fake.waits = append(fake.waits, wait) }

func failTimes(count int) func(int) error {
	return func(attempt int) error {
		if attempt <= count {
			return errFlaky
		}
		return nil
	}
}

func TestHiddenFirstTrySuccessNeverSleeps(t *testing.T) {
	defer failOnPanic(t)
	fake := &recorder{}
	attempts, err := Policy{Attempts: 3, BaseDelay: time.Second, Multiplier: 2}.Do(failTimes(0), fake.sleep)
	if attempts != 1 || err != nil || len(fake.waits) != 0 {
		t.Fatalf("Do = %d, %v with waits %v", attempts, err, fake.waits)
	}
}

func TestHiddenWaitsGrowByMultiplier(t *testing.T) {
	defer failOnPanic(t)
	fake := &recorder{}
	Policy{Attempts: 4, BaseDelay: time.Second, Multiplier: 2}.Do(failTimes(3), fake.sleep)
	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	if !reflect.DeepEqual(fake.waits, want) {
		t.Fatalf("waits = %v, want %v", fake.waits, want)
	}
}

func TestHiddenGivesUpAfterAttempts(t *testing.T) {
	defer failOnPanic(t)
	attempts, err := Policy{Attempts: 3, BaseDelay: time.Millisecond, Multiplier: 2}.Do(failTimes(10), func(time.Duration) {})
	if attempts != 3 || !errors.Is(err, errFlaky) {
		t.Fatalf("Do = %d, %v; want 3, flaky", attempts, err)
	}
}

func TestHiddenNoSleepAfterLastAttempt(t *testing.T) {
	defer failOnPanic(t)
	fake := &recorder{}
	Policy{Attempts: 3, BaseDelay: time.Millisecond, Multiplier: 2}.Do(failTimes(10), fake.sleep)
	if len(fake.waits) != 2 {
		t.Fatalf("slept %d times for 3 attempts, want 2", len(fake.waits))
	}
}

func TestHiddenPermanentErrorStopsImmediately(t *testing.T) {
	defer failOnPanic(t)
	calls := 0
	attempts, err := Policy{Attempts: 5, BaseDelay: time.Millisecond, Multiplier: 2}.Do(func(int) error {
		calls++
		return ErrPermanent
	}, func(time.Duration) {})
	if calls != 1 || attempts != 1 || !errors.Is(err, ErrPermanent) {
		t.Fatalf("calls=%d attempts=%d err=%v; want 1 call", calls, attempts, err)
	}
}

func TestHiddenWrappedPermanentErrorStops(t *testing.T) {
	defer failOnPanic(t)
	attempts, _ := Policy{Attempts: 5, BaseDelay: time.Millisecond, Multiplier: 2}.Do(func(int) error {
		return fmt.Errorf("bad request: %w", ErrPermanent)
	}, func(time.Duration) {})
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1 for a wrapped permanent error", attempts)
	}
}

func TestHiddenDelayCappedAtMax(t *testing.T) {
	defer failOnPanic(t)
	policy := Policy{Attempts: 10, BaseDelay: time.Second, MaxDelay: 5 * time.Second, Multiplier: 2}
	if got := policy.Delay(4); got != 5*time.Second {
		t.Fatalf("Delay(4) = %v, want the 5s cap", got)
	}
}

func TestHiddenDelayBelowCapUnchanged(t *testing.T) {
	defer failOnPanic(t)
	policy := Policy{Attempts: 10, BaseDelay: time.Second, MaxDelay: 5 * time.Second, Multiplier: 2}
	if got := policy.Delay(3); got != 4*time.Second {
		t.Fatalf("Delay(3) = %v, want 4s", got)
	}
}

func TestHiddenBaseAboveCapIsCapped(t *testing.T) {
	defer failOnPanic(t)
	policy := Policy{Attempts: 2, BaseDelay: 9 * time.Second, MaxDelay: 3 * time.Second, Multiplier: 2}
	if got := policy.Delay(1); got != 3*time.Second {
		t.Fatalf("Delay(1) = %v, want the 3s cap", got)
	}
}

func TestHiddenZeroMaxMeansNoCap(t *testing.T) {
	defer failOnPanic(t)
	policy := Policy{Attempts: 10, BaseDelay: time.Second, Multiplier: 2}
	if got := policy.Delay(6); got != 32*time.Second {
		t.Fatalf("Delay(6) = %v, want 32s", got)
	}
}

func TestHiddenMultiplierThree(t *testing.T) {
	defer failOnPanic(t)
	policy := Policy{Attempts: 5, BaseDelay: 10 * time.Millisecond, Multiplier: 3}
	if got := policy.Delay(3); got != 90*time.Millisecond {
		t.Fatalf("Delay(3) = %v, want 90ms", got)
	}
}

func TestHiddenZeroAttemptsStillTriesOnce(t *testing.T) {
	defer failOnPanic(t)
	calls := 0
	Policy{Attempts: 0}.Do(func(int) error { calls++; return errFlaky }, func(time.Duration) {})
	if calls != 1 {
		t.Fatalf("Attempts 0 called the operation %d times, want 1", calls)
	}
}

func TestHiddenOperationSeesAttemptNumber(t *testing.T) {
	defer failOnPanic(t)
	seen := []int{}
	Policy{Attempts: 3, Multiplier: 1}.Do(func(attempt int) error {
		seen = append(seen, attempt)
		return errFlaky
	}, func(time.Duration) {})
	if !reflect.DeepEqual(seen, []int{1, 2, 3}) {
		t.Fatalf("attempt numbers = %v, want [1 2 3]", seen)
	}
}
