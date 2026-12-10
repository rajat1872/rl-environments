package ratelimit

// A second judge for the rate-limiter task, independent of the hidden tests:
// random request timings checked against a reference bucket written straight
// from the spec (earn tokensPerSecond * elapsed seconds, never above capacity).
//
// The checker can be wrong too. Two correct implementations can disagree by one
// floating-point bit right at "exactly 1 token", and then this test would reject
// a correct fix. So every rate is a power of two (0.5, 1, 2, 4, 8) and every gap
// is a multiple of 1/8 second: each amount earned is an exact binary fraction,
// and any sane arithmetic gets bit-identical answers.

import (
	"math/rand"
	"testing"
	"time"
)

type referenceBucket struct {
	capacity, tokensPerSecond, availableTokens float64
	lastRefill                                 time.Time
}

func (reference *referenceBucket) allow(now time.Time) bool {
	reference.availableTokens += now.Sub(reference.lastRefill).Seconds() * reference.tokensPerSecond
	if reference.availableTokens > reference.capacity {
		reference.availableTokens = reference.capacity
	}
	reference.lastRefill = now
	if reference.availableTokens >= 1 {
		reference.availableTokens--
		return true
	}
	return false
}

func TestReferenceRandomTimings(t *testing.T) {
	randomSource := rand.New(rand.NewSource(1)) // fixed seed: same timings every run
	start := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	ratesPerSecond := []float64{0.5, 1, 2, 4, 8}
	const eighthOfASecond = 125 * time.Millisecond

	for trial := 0; trial < 2000; trial++ {
		capacity := 1 + randomSource.Intn(5)
		rate := ratesPerSecond[randomSource.Intn(len(ratesPerSecond))]
		candidate := New(capacity, rate, start)
		reference := &referenceBucket{capacity: float64(capacity), tokensPerSecond: rate,
			availableTokens: float64(capacity), lastRefill: start}

		now := start
		for request := 0; request < 60; request++ {
			now = now.Add(time.Duration(randomSource.Intn(17)) * eighthOfASecond) // 0..2s, often 0
			got, want := candidate.Allow(now), reference.allow(now)
			if got != want {
				t.Fatalf("trial %d (capacity %d, rate %v/s), request %d at +%v: Allow = %v, want %v",
					trial, capacity, rate, request, now.Sub(start), got, want)
			}
		}
	}
}
