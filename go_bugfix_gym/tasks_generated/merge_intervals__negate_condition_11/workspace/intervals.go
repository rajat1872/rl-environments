// Package intervals merges overlapping booking slots.
package intervals

import "sort"

// Slot is a closed interval [Start, End] in minutes since midnight.
type Slot struct {
	Start int
	End   int
}

// Merge combines every group of overlapping or touching slots into one
// slot and returns the result sorted by Start. The input may be in any order.
// Merge does not modify slots.
func Merge(slots []Slot) []Slot {
	if len(slots) == 0 {
		return nil
	}

	// Sort a copy so the caller's slice is left untouched.
	sorted := append([]Slot(nil), slots...)
	sort.Slice(sorted, func(left, right int) bool {
		return sorted[left].Start < sorted[right].Start
	})

	merged := []Slot{sorted[0]}
	for _, slot := range sorted[1:] {
		last := &merged[len(merged)-1]
		// Overlapping or touching: extend the last merged slot.
		if slot.Start <= last.End {
			if !(slot.End > last.End) {
				last.End = slot.End
			}
			continue
		}
		merged = append(merged, slot)
	}
	return merged
}
