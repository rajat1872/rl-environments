package intervals

// A second judge for the merge task, independent of the hidden tests: random
// slot lists checked against a brute-force answer that never sorts anything.
//
// Brute force: paint every slot onto a number line, then read off the painted
// runs. Slots are closed and touching ones merge ([0,50] + [50,60]), but [60] and
// [61] are separate slots with a gap between them. So the line has two cells per
// minute: minute m is cell 2m, and the gap after it is cell 2m+1. [50,60] paints
// cells 100..120, [61,70] paints 122..140, and cell 121 stays empty.

import (
	"math/rand"
	"reflect"
	"testing"
)

func referenceMerge(slots []Slot) []Slot {
	const lastMinute = 100
	painted := make([]bool, 2*lastMinute+2)
	for _, slot := range slots {
		for cell := 2 * slot.Start; cell <= 2*slot.End; cell++ {
			painted[cell] = true
		}
	}

	var merged []Slot
	runStartCell := -1
	for cell, isPainted := range painted {
		switch {
		case isPainted && runStartCell < 0:
			runStartCell = cell
		case !isPainted && runStartCell >= 0:
			// Runs always start and end on even cells, so halving gives whole minutes.
			merged = append(merged, Slot{Start: runStartCell / 2, End: (cell - 1) / 2})
			runStartCell = -1
		}
	}
	return merged
}

func TestReferenceRandomSlots(t *testing.T) {
	randomSource := rand.New(rand.NewSource(1)) // fixed seed: same inputs every run

	for trial := 0; trial < 3000; trial++ {
		slotCount := randomSource.Intn(9) // 0..8 slots, any order, nesting allowed
		slots := make([]Slot, slotCount)
		for index := range slots {
			start := randomSource.Intn(80)
			slots[index] = Slot{Start: start, End: start + randomSource.Intn(16)}
		}
		inputBefore := append([]Slot(nil), slots...)

		got := Merge(slots)
		want := referenceMerge(slots)

		if !sameSlots(got, want) {
			t.Fatalf("trial %d: Merge(%v) = %v, want %v", trial, inputBefore, got, want)
		}
		if !sameSlots(slots, inputBefore) {
			t.Fatalf("trial %d: Merge modified its input: %v became %v", trial, inputBefore, slots)
		}
	}
}

// sameSlots treats nil and an empty slice as equal: both mean "no slots".
// (reflect.DeepEqual says nil != []Slot{}. The first version of this test used it
// and wrongly failed the oracle on empty input; the audit's label check caught it.)
func sameSlots(left, right []Slot) bool {
	if len(left) == 0 && len(right) == 0 {
		return true
	}
	return reflect.DeepEqual(left, right)
}
