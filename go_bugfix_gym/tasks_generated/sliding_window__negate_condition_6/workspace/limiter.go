// Package slidingwindow is a sliding-log rate limiter: at most limit requests in any window.
package slidingwindow

import "time"

// Limiter remembers the times of accepted requests still inside the window.
type Limiter struct {
	limit    int
	window   time.Duration
	accepted []time.Time
}

// New allows at most limit requests per window. Time is passed in, so it is testable.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window}
}

// Allow reports whether a request at now may proceed, recording it if so.
func (limiter *Limiter) Allow(now time.Time) bool {
	limiter.forget(now)
	if len(limiter.accepted) < limiter.limit {
		limiter.accepted = append(limiter.accepted, now)
		return true
	}
	return false
}

// Remaining is how many more requests would be allowed at now.
func (limiter *Limiter) Remaining(now time.Time) int {
	limiter.forget(now)
	return limiter.limit - len(limiter.accepted)
}

// RetryAfter is how long until a request would be allowed (0 if allowed now).
func (limiter *Limiter) RetryAfter(now time.Time) time.Duration {
	limiter.forget(now)
	if !(len(limiter.accepted) < limiter.limit) {
		return 0
	}
	return limiter.accepted[0].Add(limiter.window).Sub(now)
}

// forget drops requests that are a full window or more in the past.
func (limiter *Limiter) forget(now time.Time) {
	cutoff := now.Add(-limiter.window)
	expired := 0
	for expired < len(limiter.accepted) && !limiter.accepted[expired].After(cutoff) {
		expired++
	}
	limiter.accepted = limiter.accepted[expired:]
}
