package shortestpath

import (
	"reflect"
	"testing"
)

func TestDirectEdge(t *testing.T) {
	cost, path := Shortest([]Edge{{"a", "b", 4}}, "a", "b")
	if cost != 4 || !reflect.DeepEqual(path, []string{"a", "b"}) {
		t.Fatalf("Shortest = %d, %v", cost, path)
	}
}

func TestTwoHops(t *testing.T) {
	cost, _ := Shortest([]Edge{{"a", "b", 1}, {"b", "c", 2}}, "a", "c")
	if cost != 3 {
		t.Fatalf("cost = %d, want 3", cost)
	}
}
