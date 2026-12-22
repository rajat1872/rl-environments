package unionfind

import "testing"

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenInitiallyDisconnected(t *testing.T) {
	defer failOnPanic(t)
	if New(3).Connected(0, 2) {
		t.Fatalf("0 and 2 connected before any Union")
	}
}

func TestHiddenConnectedIsTransitive(t *testing.T) {
	defer failOnPanic(t)
	sets := New(3)
	sets.Union(0, 1)
	sets.Union(1, 2)
	if !sets.Connected(0, 2) {
		t.Fatalf("0-1 and 1-2 joined but 0 and 2 not connected")
	}
}

func TestHiddenUnionSameSetReturnsFalse(t *testing.T) {
	defer failOnPanic(t)
	sets := New(2)
	sets.Union(0, 1)
	if sets.Union(1, 0) {
		t.Fatalf("Union of an already-joined pair = true")
	}
}

func TestHiddenUnionNewPairReturnsTrue(t *testing.T) {
	defer failOnPanic(t)
	if !New(2).Union(0, 1) {
		t.Fatalf("first Union(0, 1) = false")
	}
}

func TestHiddenComponentsDecrementOnUnion(t *testing.T) {
	defer failOnPanic(t)
	sets := New(4)
	sets.Union(0, 1)
	sets.Union(2, 3)
	if got := sets.Components(); got != 2 {
		t.Fatalf("Components() = %d, want 2", got)
	}
}

func TestHiddenComponentsUnchangedOnRepeat(t *testing.T) {
	defer failOnPanic(t)
	sets := New(3)
	sets.Union(0, 1)
	sets.Union(0, 1)
	if got := sets.Components(); got != 2 {
		t.Fatalf("Components() = %d, want 2", got)
	}
}

func TestHiddenSizeOfSingleton(t *testing.T) {
	defer failOnPanic(t)
	if got := New(3).SizeOf(2); got != 1 {
		t.Fatalf("SizeOf(2) = %d, want 1", got)
	}
}

func TestHiddenSizeOfMergedGroups(t *testing.T) {
	defer failOnPanic(t)
	sets := New(5)
	sets.Union(0, 1)
	sets.Union(2, 3)
	sets.Union(3, 4)
	sets.Union(1, 4)
	if got := sets.SizeOf(0); got != 5 {
		t.Fatalf("SizeOf(0) = %d, want 5", got)
	}
}

func TestHiddenFindIsSelfInitially(t *testing.T) {
	defer failOnPanic(t)
	if got := New(4).Find(3); got != 3 {
		t.Fatalf("Find(3) = %d, want 3", got)
	}
}

func TestHiddenSeparateGroupsStaySeparate(t *testing.T) {
	defer failOnPanic(t)
	sets := New(4)
	sets.Union(0, 1)
	sets.Union(2, 3)
	if sets.Connected(1, 2) {
		t.Fatalf("groups {0,1} and {2,3} reported connected")
	}
}

func TestHiddenLongChainFindsOneRoot(t *testing.T) {
	defer failOnPanic(t)
	sets := New(50)
	for element := 1; element < 50; element++ {
		sets.Union(element-1, element)
	}
	if sets.Components() != 1 || sets.Find(0) != sets.Find(49) {
		t.Fatalf("chain of 50: Components=%d", sets.Components())
	}
}

func TestHiddenSmallerJoinsLarger(t *testing.T) {
	defer failOnPanic(t)
	sets := New(4)
	sets.Union(0, 1)
	sets.Union(0, 2)
	big := sets.Find(0)
	sets.Union(3, 0)
	if sets.Find(3) != big {
		t.Fatalf("the single element should join the bigger set's root %d, got %d", big, sets.Find(3))
	}
}
