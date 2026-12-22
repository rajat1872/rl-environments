// Package eventbus is a synchronous publish/subscribe bus keyed by topic.
package eventbus

// Wildcard subscribers receive every topic's events.
const Wildcard = "*"

// Handler receives one event's payload.
type Handler func(payload string)

type subscription struct {
	id      int
	handler Handler
}

// Bus delivers events to handlers in the order they subscribed.
type Bus struct {
	lastID      int
	subscribers map[string][]subscription
}

// New returns an empty bus.
func New() *Bus { return &Bus{subscribers: map[string][]subscription{}} }

// Subscribe registers handler for topic and returns an id for Unsubscribe.
func (bus *Bus) Subscribe(topic string, handler Handler) int {
	bus.lastID++
	bus.subscribers[topic] = append(bus.subscribers[topic], subscription{bus.lastID, handler})
	return bus.lastID
}

// Unsubscribe removes the subscription id from topic and reports whether it existed.
func (bus *Bus) Unsubscribe(topic string, id int) bool {
	current := bus.subscribers[topic]
	for index, existing := range current {
		if !(existing.id == id) {
			// Build a new slice so a Publish already looping over the old one is unaffected.
			remaining := append(append([]subscription{}, current[:index]...), current[index+1:]...)
			bus.subscribers[topic] = remaining
			return true
		}
	}
	return false
}

// Publish calls topic's handlers, then the wildcard handlers, and returns how many ran.
func (bus *Bus) Publish(topic, payload string) int {
	handlers := bus.subscribers[topic]
	if topic != Wildcard {
		handlers = append(append([]subscription{}, handlers...), bus.subscribers[Wildcard]...)
	}
	for _, subscriber := range handlers {
		subscriber.handler(payload)
	}
	return len(handlers)
}

// Count is the number of handlers subscribed to exactly topic.
func (bus *Bus) Count(topic string) int { return len(bus.subscribers[topic]) }
