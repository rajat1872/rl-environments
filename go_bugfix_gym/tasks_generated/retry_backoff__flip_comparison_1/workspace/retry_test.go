package retry

import (
	"errors"
	"testing"
	"time"
)

func TestSucceedsAfterOneFailure(t *testing.T) {
	policy := Policy{Attempts: 3, BaseDelay: time.Second, Multiplier: 2}
	attempts, err := policy.Do(func(attempt int) error {
		if attempt == 1 {
			return errors.New("flaky")
		}
		return nil
	}, func(time.Duration) {})
	if err != nil || attempts != 2 {
		t.Fatalf("Do = %d, %v; want 2, nil", attempts, err)
	}
}

func TestFirstRetryWaitsBaseDelay(t *testing.T) {
	policy := Policy{Attempts: 3, BaseDelay: 100 * time.Millisecond, Multiplier: 2}
	if got := policy.Delay(1); got != 100*time.Millisecond {
		t.Fatalf("Delay(1) = %v, want 100ms", got)
	}
}
