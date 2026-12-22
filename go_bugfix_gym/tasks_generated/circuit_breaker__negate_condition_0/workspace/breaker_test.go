package breaker

import (
	"testing"
	"time"
)

var startTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestClosedAllowsCalls(t *testing.T) {
	if !New(3, time.Minute).Allow(startTime) {
		t.Fatalf("a new breaker should allow calls")
	}
}

func TestOpensAfterRepeatedFailures(t *testing.T) {
	breaker := New(2, time.Minute)
	breaker.RecordFailure(startTime)
	breaker.RecordFailure(startTime)
	if breaker.Allow(startTime) {
		t.Fatalf("breaker should be open after 2 failures")
	}
}
