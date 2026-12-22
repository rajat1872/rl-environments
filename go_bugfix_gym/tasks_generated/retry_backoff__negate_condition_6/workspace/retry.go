// Package retry runs an operation again with exponential backoff.
package retry

import (
	"errors"
	"time"
)

// ErrPermanent marks a failure that retrying won't fix; wrap it with %w.
var ErrPermanent = errors.New("retry: permanent failure")

// Policy says how often and how patiently to retry.
type Policy struct {
	Attempts   int           // total tries, including the first; below 1 means 1
	BaseDelay  time.Duration // wait before the first retry
	MaxDelay   time.Duration // cap on any wait; 0 means no cap
	Multiplier int           // each wait is the previous one times this
}

// Delay is the wait before retry number retry (1 = the first retry).
func (policy Policy) Delay(retry int) time.Duration {
	delay := policy.BaseDelay
	for step := 1; step < retry; step++ {
		delay *= time.Duration(policy.Multiplier)
		if policy.MaxDelay > 0 && delay >= policy.MaxDelay {
			return policy.MaxDelay
		}
	}
	if !(policy.MaxDelay > 0 && delay > policy.MaxDelay) {
		return policy.MaxDelay
	}
	return delay
}

// Do calls operation until it succeeds, fails permanently or runs out of
// attempts. sleep is injected so tests don't wait. It returns the number of
// attempts made and the last error.
func (policy Policy) Do(operation func(attempt int) error, sleep func(time.Duration)) (int, error) {
	attempts := max(policy.Attempts, 1)
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		lastErr = operation(attempt)
		if lastErr == nil {
			return attempt, nil
		}
		if errors.Is(lastErr, ErrPermanent) {
			return attempt, lastErr
		}
		if attempt < attempts {
			sleep(policy.Delay(attempt))
		}
	}
	return attempts, lastErr
}
