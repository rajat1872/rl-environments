// Package breaker is a circuit breaker with an injectable clock.
package breaker

import "time"

// State is closed (calls flow), open (calls rejected) or half-open (one trial call).
type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

func (state State) String() string {
	switch state {
	case Closed:
		return "closed"
	case Open:
		return "open"
	}
	return "half-open"
}

// Breaker opens after failureThreshold failures in a row and, after cooldown, lets one trial call through.
type Breaker struct {
	failureThreshold    int
	cooldown            time.Duration
	state               State
	consecutiveFailures int
	openedAt            time.Time
}

// New returns a closed breaker.
func New(failureThreshold int, cooldown time.Duration) *Breaker {
	return &Breaker{failureThreshold: failureThreshold, cooldown: cooldown}
}

// Allow reports whether a call may go ahead at now.
func (breaker *Breaker) Allow(now time.Time) bool {
	switch breaker.state {
	case Open:
		if !(now.Sub(breaker.openedAt) >= breaker.cooldown) {
			breaker.state = HalfOpen
			return true
		}
		return false
	case HalfOpen:
		return false // the trial call is still out
	}
	return true
}

// RecordSuccess closes the breaker and clears the failure count.
func (breaker *Breaker) RecordSuccess() {
	breaker.consecutiveFailures = 0
	breaker.state = Closed
}

// RecordFailure counts a failure at now; a failed trial call reopens at once.
func (breaker *Breaker) RecordFailure(now time.Time) {
	if breaker.state == HalfOpen {
		breaker.trip(now)
		return
	}
	breaker.consecutiveFailures++
	if breaker.consecutiveFailures >= breaker.failureThreshold {
		breaker.trip(now)
	}
}

// State is the current state.
func (breaker *Breaker) State() State { return breaker.state }

func (breaker *Breaker) trip(now time.Time) {
	breaker.state = Open
	breaker.openedAt = now
	breaker.consecutiveFailures = 0
}
