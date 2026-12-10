// LABEL: wrong
// WHY: Fixes the fractional seconds, but also deletes the capacity check, so a
// long idle period lets through an unlimited burst.

// Package ratelimit is a token-bucket rate limiter with an injectable clock.
package ratelimit

import "time"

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
	elapsedSeconds := now.Sub(limiter.lastRefill).Seconds()
	earnedTokens := elapsedSeconds * limiter.tokensPerSecond
	limiter.availableTokens += earnedTokens
	limiter.lastRefill = now
}
