package unionfind

import "testing"

func TestUnionConnects(t *testing.T) {
	sets := New(4)
	sets.Union(0, 1)
	if !sets.Connected(0, 1) {
		t.Fatalf("0 and 1 not connected after Union")
	}
}

func TestNewStartsWithEachAlone(t *testing.T) {
	if got := New(5).Components(); got != 5 {
		t.Fatalf("Components() = %d, want 5", got)
	}
}
