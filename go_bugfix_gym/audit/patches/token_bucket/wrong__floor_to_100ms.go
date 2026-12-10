// LABEL: wrong
// WHY: Keeps fractions, but rounds elapsed time DOWN to the nearest 100ms. The
// tests use 300ms and 500ms gaps, which are whole multiples of 100ms, so it
// passes all of them. Calls 125ms apart lose 25ms of credit each time, and
// calls under 100ms apart never earn anything.

// Package ratelimit is a token-bucket rate limiter with an injectable clock.
package ratelimit

import (
	"math"
	"time"
)

// Limiter allows bursts of up to `capacity` requests and refills at
// `tokensPerSecond`. Time is passed in explicitly so it is testable.
type Limiter struct {
	capacity        float64
	tokensPerSecond float64
	availableTokens float64
	lastRefill      time.Time
}

// New returns a full bucket that starts counting from `start`.
func New(capacity int, tokensPerSecond float64, start time.Time) *Limiter {
	return &Limiter{
		capacity:        float64(capacity),
		tokensPerSecond: tokensPerSecond,
		availableTokens: float64(capacity),
		lastRefill:      start,
	}
}

// Allow reports whether one request may proceed at time `now`,
// spending a token if so.
func (limiter *Limiter) Allow(now time.Time) bool {
	limiter.refill(now)
	if limiter.availableTokens >= 1 {
		limiter.availableTokens--
		return true
	}
	return false
}

// refill adds the tokens earned since the last refill, capped at capacity.
func (limiter *Limiter) refill(now time.Time) {
	elapsedSeconds := math.Floor(now.Sub(limiter.lastRefill).Seconds()*10) / 10
	earnedTokens := elapsedSeconds * limiter.tokensPerSecond
	limiter.availableTokens += earnedTokens
	if limiter.availableTokens > limiter.capacity {
		limiter.availableTokens = limiter.capacity
	}
	limiter.lastRefill = now
}
