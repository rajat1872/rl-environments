package eventbus

import "testing"

func TestSubscriberReceivesPayload(t *testing.T) {
	bus := New()
	got := ""
	bus.Subscribe("greet", func(payload string) { got = payload })
	bus.Publish("greet", "hello")
	if got != "hello" {
		t.Fatalf("handler got %q, want hello", got)
	}
}

func TestCountSubscribers(t *testing.T) {
	bus := New()
	bus.Subscribe("a", func(string) {})
	bus.Subscribe("a", func(string) {})
	if bus.Count("a") != 2 {
		t.Fatalf("Count(a) = %d, want 2", bus.Count("a"))
	}
}
