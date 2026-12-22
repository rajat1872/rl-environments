package eventbus

import (
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenPublishWithoutSubscribers(t *testing.T) {
	defer failOnPanic(t)
	if got := New().Publish("nobody", "x"); got != 0 {
		t.Fatalf("Publish = %d, want 0", got)
	}
}

func TestHiddenDeliveryInSubscriptionOrder(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	calls := []string{}
	for _, name := range []string{"first", "second", "third"} {
		name := name
		bus.Subscribe("t", func(string) { calls = append(calls, name) })
	}
	bus.Publish("t", "")
	if !reflect.DeepEqual(calls, []string{"first", "second", "third"}) {
		t.Fatalf("order = %v", calls)
	}
}

func TestHiddenOtherTopicNotCalled(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	called := false
	bus.Subscribe("a", func(string) { called = true })
	bus.Publish("b", "")
	if called {
		t.Fatalf("handler for a ran on a publish to b")
	}
}

func TestHiddenUnsubscribeStopsDelivery(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	calls := 0
	id := bus.Subscribe("a", func(string) { calls++ })
	bus.Unsubscribe("a", id)
	bus.Publish("a", "")
	if calls != 0 {
		t.Fatalf("unsubscribed handler ran %d times", calls)
	}
}

func TestHiddenUnsubscribeKeepsOthers(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	calls := []int{}
	first := bus.Subscribe("a", func(string) { calls = append(calls, 1) })
	bus.Subscribe("a", func(string) { calls = append(calls, 2) })
	bus.Subscribe("a", func(string) { calls = append(calls, 3) })
	bus.Unsubscribe("a", first)
	bus.Publish("a", "")
	if !reflect.DeepEqual(calls, []int{2, 3}) {
		t.Fatalf("calls = %v, want [2 3]", calls)
	}
}

func TestHiddenUnsubscribeUnknownIDReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	bus.Subscribe("a", func(string) {})
	if bus.Unsubscribe("a", 999) {
		t.Fatalf("Unsubscribe(999) = true")
	}
}

func TestHiddenUnsubscribeWrongTopicReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	id := bus.Subscribe("a", func(string) {})
	if bus.Unsubscribe("b", id) || bus.Count("a") != 1 {
		t.Fatalf("Unsubscribe on the wrong topic removed something")
	}
}

func TestHiddenIDsAreUnique(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	first := bus.Subscribe("a", func(string) {})
	second := bus.Subscribe("b", func(string) {})
	if first == second {
		t.Fatalf("two subscriptions share id %d", first)
	}
}

func TestHiddenWildcardSeesEveryTopic(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	seen := []string{}
	bus.Subscribe(Wildcard, func(payload string) { seen = append(seen, payload) })
	bus.Publish("a", "1")
	bus.Publish("b", "2")
	if !reflect.DeepEqual(seen, []string{"1", "2"}) {
		t.Fatalf("wildcard saw %v", seen)
	}
}

func TestHiddenWildcardRunsAfterTopicHandlers(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	order := []string{}
	bus.Subscribe(Wildcard, func(string) { order = append(order, "wildcard") })
	bus.Subscribe("a", func(string) { order = append(order, "topic") })
	bus.Publish("a", "")
	if !reflect.DeepEqual(order, []string{"topic", "wildcard"}) {
		t.Fatalf("order = %v", order)
	}
}

func TestHiddenPublishToWildcardNotDoubled(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	calls := 0
	bus.Subscribe(Wildcard, func(string) { calls++ })
	if got := bus.Publish(Wildcard, ""); got != 1 || calls != 1 {
		t.Fatalf("Publish(*) = %d with %d calls, want 1", got, calls)
	}
}

func TestHiddenPublishReturnsHandlerCount(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	bus.Subscribe("a", func(string) {})
	bus.Subscribe("a", func(string) {})
	bus.Subscribe(Wildcard, func(string) {})
	if got := bus.Publish("a", ""); got != 3 {
		t.Fatalf("Publish = %d, want 3", got)
	}
}

func TestHiddenUnsubscribeDuringPublishDoesNotSkip(t *testing.T) {
	defer failOnPanic(t)
	bus := New()
	calls := []int{}
	var firstID int
	firstID = bus.Subscribe("a", func(string) {
		calls = append(calls, 1)
		bus.Unsubscribe("a", firstID)
	})
	bus.Subscribe("a", func(string) { calls = append(calls, 2) })
	bus.Publish("a", "")
	if !reflect.DeepEqual(calls, []int{1, 2}) {
		t.Fatalf("calls = %v, want [1 2]", calls)
	}
}
