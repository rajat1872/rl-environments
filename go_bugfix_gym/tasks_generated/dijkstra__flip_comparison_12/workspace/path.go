// Package shortestpath finds the cheapest route in a directed graph (Dijkstra).
package shortestpath

// Edge is a one-way link with a non-negative cost.
type Edge struct {
	From, To string
	Cost     int
}

// Shortest returns the cheapest cost from start to goal and the nodes on that
// path, start and goal included. If goal can't be reached it returns -1, nil.
func Shortest(edges []Edge, start, goal string) (int, []string) {
	adjacency := map[string][]Edge{}
	for _, edge := range edges {
		adjacency[edge.From] = append(adjacency[edge.From], edge)
	}
	best := map[string]int{start: 0}
	previous := map[string]string{}
	done := map[string]bool{}
	for {
		// Pick the cheapest unfinished node; a scan is fine for small graphs.
		current, found := "", false
		for node, cost := range best {
			if done[node] {
				continue
			}
			if !found || cost < best[current] || (cost == best[current] && node < current) {
				current, found = node, true
			}
		}
		if !found {
			return -1, nil
		}
		if current == goal {
			break
		}
		done[current] = true
		for _, edge := range adjacency[current] {
			candidate := best[current] + edge.Cost
			if known, seen := best[edge.To]; !seen || candidate <= known {
				best[edge.To] = candidate
				previous[edge.To] = current
			}
		}
	}
	path := []string{goal}
	for node := goal; node != start; {
		node = previous[node]
		path = append(path, node)
	}
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
	return best[goal], path
}
