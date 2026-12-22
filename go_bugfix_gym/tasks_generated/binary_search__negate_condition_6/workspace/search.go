// Package search does binary search on sorted int slices.
package search

// LowerBound is the first index whose value is >= target (len(sorted) if none).
func LowerBound(sorted []int, target int) int {
	low, high := 0, len(sorted)
	for low < high {
		middle := low + (high-low)/2
		if !(sorted[middle] < target) {
			low = middle + 1
		} else {
			high = middle
		}
	}
	return low
}

// UpperBound is the first index whose value is > target (len(sorted) if none).
func UpperBound(sorted []int, target int) int {
	low, high := 0, len(sorted)
	for low < high {
		middle := low + (high-low)/2
		if sorted[middle] <= target {
			low = middle + 1
		} else {
			high = middle
		}
	}
	return low
}

// Contains reports whether target is in sorted.
func Contains(sorted []int, target int) bool {
	index := LowerBound(sorted, target)
	return index < len(sorted) && sorted[index] == target
}

// CountInRange is how many values lie in [low, high].
func CountInRange(sorted []int, low, high int) int {
	if low > high {
		return 0
	}
	return UpperBound(sorted, high) - LowerBound(sorted, low)
}

// Insert returns a new sorted slice with value added; sorted itself is not changed.
func Insert(sorted []int, value int) []int {
	index := UpperBound(sorted, value)
	result := make([]int, 0, len(sorted)+1)
	result = append(result, sorted[:index]...)
	result = append(result, value)
	return append(result, sorted[index:]...)
}
