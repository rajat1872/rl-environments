package shortestpath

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

func TestHiddenStartIsGoal(t *testing.T) {
	defer failOnPanic(t)
	cost, path := Shortest([]Edge{{"a", "b", 1}}, "a", "a")
	if cost != 0 || !reflect.DeepEqual(path, []string{"a"}) {
		t.Fatalf("Shortest(a, a) = %d, %v; want 0, [a]", cost, path)
	}
}

func TestHiddenCheaperIndirectRouteWins(t *testing.T) {
	defer failOnPanic(t)
	edges := []Edge{{"a", "c", 10}, {"a", "b", 2}, {"b", "c", 3}}
	cost, path := Shortest(edges, "a", "c")
	if cost != 5 || !reflect.DeepEqual(path, []string{"a", "b", "c"}) {
		t.Fatalf("Shortest = %d, %v; want 5 via b", cost, path)
	}
}

func TestHiddenUnreachableReturnsMinusOne(t *testing.T) {
	defer failOnPanic(t)
	cost, path := Shortest([]Edge{{"a", "b", 1}}, "a", "z")
	if cost != -1 || path != nil {
		t.Fatalf("Shortest to z = %d, %v; want -1, nil", cost, path)
	}
}

func TestHiddenEdgesAreOneWay(t *testing.T) {
	defer failOnPanic(t)
	if cost, _ := Shortest([]Edge{{"a", "b", 1}}, "b", "a"); cost != -1 {
		t.Fatalf("b->a over an a->b edge cost %d, want -1", cost)
	}
}

func TestHiddenZeroCostEdge(t *testing.T) {
	defer failOnPanic(t)
	cost, path := Shortest([]Edge{{"a", "b", 0}, {"b", "c", 0}}, "a", "c")
	if cost != 0 || len(path) != 3 {
		t.Fatalf("Shortest = %d, %v; want 0 over 3 nodes", cost, path)
	}
}

func TestHiddenParallelEdgesTakeCheapest(t *testing.T) {
	defer failOnPanic(t)
	if cost, _ := Shortest([]Edge{{"a", "b", 9}, {"a", "b", 4}}, "a", "b"); cost != 4 {
		t.Fatalf("cost = %d, want 4", cost)
	}
}

func TestHiddenMoreHopsButCheaper(t *testing.T) {
	defer failOnPanic(t)
	edges := []Edge{{"s", "t", 7}, {"s", "x", 1}, {"x", "y", 1}, {"y", "z", 1}, {"z", "t", 1}}
	cost, path := Shortest(edges, "s", "t")
	if cost != 4 || !reflect.DeepEqual(path, []string{"s", "x", "y", "z", "t"}) {
		t.Fatalf("Shortest = %d, %v", cost, path)
	}
}

func TestHiddenLaterImprovementUpdatesPath(t *testing.T) {
	defer failOnPanic(t)
	edges := []Edge{{"a", "c", 5}, {"a", "b", 1}, {"b", "c", 1}, {"c", "d", 1}}
	cost, path := Shortest(edges, "a", "d")
	if cost != 3 || !reflect.DeepEqual(path, []string{"a", "b", "c", "d"}) {
		t.Fatalf("Shortest = %d, %v", cost, path)
	}
}

func TestHiddenCyclesDoNotLoop(t *testing.T) {
	defer failOnPanic(t)
	edges := []Edge{{"a", "b", 1}, {"b", "a", 1}, {"b", "c", 5}}
	if cost, _ := Shortest(edges, "a", "c"); cost != 6 {
		t.Fatalf("cost = %d, want 6", cost)
	}
}

func TestHiddenUnknownStart(t *testing.T) {
	defer failOnPanic(t)
	if cost, _ := Shortest([]Edge{{"a", "b", 1}}, "q", "b"); cost != -1 {
		t.Fatalf("cost from an unknown start = %d, want -1", cost)
	}
}

func TestHiddenEqualCostTieGoesToSmallerName(t *testing.T) {
	defer failOnPanic(t)
	edges := []Edge{{"s", "y", 1}, {"s", "b", 1}, {"y", "t", 1}, {"b", "t", 1}}
	_, path := Shortest(edges, "s", "t")
	if !reflect.DeepEqual(path, []string{"s", "b", "t"}) {
		t.Fatalf("path = %v, want [s b t]: b is settled first", path)
	}
}
