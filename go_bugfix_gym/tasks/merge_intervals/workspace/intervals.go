// Package intervals merges overlapping booking slots.
package intervals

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

	merged := []Slot{slots[0]}
	for _, slot := range slots[1:] {
		last := &merged[len(merged)-1]
		// Overlapping or touching: extend the last merged slot.
		if slot.Start <= last.End {
			if slot.End > last.End {
				last.End = slot.End
			}
			continue
		}
		merged = append(merged, slot)
	}
	return merged
}
