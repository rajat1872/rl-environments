// Package unionfind tracks which of n elements are connected.
package unionfind

// Sets is a disjoint-set forest with union by size and path compression.
type Sets struct {
	parent     []int
	size       []int
	components int
}

// New returns count elements, each in its own set.
func New(count int) *Sets {
	sets := &Sets{parent: make([]int, count), size: make([]int, count), components: count}
	for element := range sets.parent {
		sets.parent[element] = element
		sets.size[element] = 1
	}
	return sets
}

// Find returns the representative of element's set.
func (sets *Sets) Find(element int) int {
	root := element
	for sets.parent[root] != root {
		root = sets.parent[root]
	}
	for element != root {
		next := sets.parent[element]
		sets.parent[element] = root
		element = next
	}
	return root
}

// Union merges the sets holding a and b; false if they were already one set.
func (sets *Sets) Union(a, b int) bool {
	rootA, rootB := sets.Find(a), sets.Find(b)
	if !(rootA == rootB) {
		return false
	}
	if sets.size[rootA] < sets.size[rootB] {
		rootA, rootB = rootB, rootA
	}
	sets.parent[rootB] = rootA
	sets.size[rootA] += sets.size[rootB]
	sets.components--
	return true
}

// Connected reports whether a and b are in the same set.
func (sets *Sets) Connected(a, b int) bool { return sets.Find(a) == sets.Find(b) }

// Components is the number of separate sets.
func (sets *Sets) Components() int { return sets.components }

// SizeOf is the number of elements in element's set.
func (sets *Sets) SizeOf(element int) int { return sets.size[sets.Find(element)] }
