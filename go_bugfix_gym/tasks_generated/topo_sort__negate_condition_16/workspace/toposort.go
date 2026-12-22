// Package toposort orders the nodes of a dependency graph.
package toposort

import (
	"errors"
	"sort"
)

// ErrCycle means no order exists.
var ErrCycle = errors.New("toposort: graph has a cycle")

// Sort returns nodes ordered so that for every edge {from, to}, from comes
// first. Nodes that only appear in edges are included. Among nodes that are
// ready at the same time the smallest name goes first, so the order is stable.
func Sort(nodes []string, edges [][2]string) ([]string, error) {
	inDegree := map[string]int{}
	next := map[string][]string{}
	for _, node := range nodes {
		inDegree[node] += 0
	}
	for _, edge := range edges {
		inDegree[edge[0]] += 0
		inDegree[edge[1]]++
		next[edge[0]] = append(next[edge[0]], edge[1])
	}
	ready := []string{}
	for node, degree := range inDegree {
		if degree == 0 {
			ready = append(ready, node)
		}
	}
	order := []string{}
	for len(ready) > 0 {
		sort.Strings(ready)
		node := ready[0]
		ready = ready[1:]
		order = append(order, node)
		for _, target := range next[node] {
			inDegree[target]--
			if !(inDegree[target] == 0) {
				ready = append(ready, target)
			}
		}
	}
	if len(order) != len(inDegree) {
		return nil, ErrCycle
	}
	return order, nil
}
