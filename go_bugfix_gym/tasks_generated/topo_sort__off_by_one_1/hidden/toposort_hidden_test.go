package toposort

import (
	"errors"
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func expectOrder(t *testing.T, nodes []string, edges [][2]string, want []string) {
	t.Helper()
	got, err := Sort(nodes, edges)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Sort(%v, %v) = %v, %v; want %v", nodes, edges, got, err, want)
	}
}

func TestHiddenEmptyGraph(t *testing.T) {
	defer failOnPanic(t)
	got, err := Sort(nil, nil)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("Sort(nil, nil) = %#v, %v; want empty non-nil", got, err)
	}
}

func TestHiddenSingleNode(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, []string{"x"}, nil, []string{"x"})
}

func TestHiddenChainOrder(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, nil, [][2]string{{"c", "b"}, {"b", "a"}}, []string{"c", "b", "a"})
}

func TestHiddenTieBreakIsAlphabetical(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, nil, [][2]string{{"root", "zeta"}, {"root", "alpha"}}, []string{"root", "alpha", "zeta"})
}

func TestHiddenNewlyReadyNodesJoinTheTieBreak(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, []string{"m"}, [][2]string{{"b", "a"}}, []string{"b", "a", "m"})
}

func TestHiddenIsolatedNodesIncluded(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, []string{"lonely", "a"}, [][2]string{{"a", "b"}}, []string{"a", "b", "lonely"})
}

func TestHiddenDiamond(t *testing.T) {
	defer failOnPanic(t)
	edges := [][2]string{{"top", "left"}, {"top", "right"}, {"left", "bottom"}, {"right", "bottom"}}
	expectOrder(t, nil, edges, []string{"top", "left", "right", "bottom"})
}

func TestHiddenDuplicateEdgesCountedTwice(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, nil, [][2]string{{"a", "b"}, {"a", "b"}}, []string{"a", "b"})
}

func TestHiddenDuplicateNodesListedOnce(t *testing.T) {
	defer failOnPanic(t)
	expectOrder(t, []string{"a", "a"}, nil, []string{"a"})
}

func TestHiddenSelfLoopIsCycle(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Sort(nil, [][2]string{{"a", "a"}}); !errors.Is(err, ErrCycle) {
		t.Fatalf("self loop: err = %v, want ErrCycle", err)
	}
}

func TestHiddenTwoNodeCycle(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Sort(nil, [][2]string{{"a", "b"}, {"b", "a"}}); !errors.Is(err, ErrCycle) {
		t.Fatalf("a<->b: err = %v, want ErrCycle", err)
	}
}

func TestHiddenCycleReturnsNoOrder(t *testing.T) {
	defer failOnPanic(t)
	if order, _ := Sort(nil, [][2]string{{"a", "b"}, {"b", "a"}}); order != nil {
		t.Fatalf("cycle returned a partial order %v", order)
	}
}

func TestHiddenCycleBehindValidNodes(t *testing.T) {
	defer failOnPanic(t)
	edges := [][2]string{{"start", "x"}, {"x", "y"}, {"y", "x"}}
	if _, err := Sort(nil, edges); !errors.Is(err, ErrCycle) {
		t.Fatalf("cycle reached from a valid start: err = %v, want ErrCycle", err)
	}
}
