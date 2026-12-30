package dijkstra

import (
	"iter"
	"slices"
)

// SimplePaths yields independent node slices in depth-first insertion order,
// ignoring weights. Missing endpoints yield nothing. Break to stop early.
// Do not mutate the graph during iteration.
func (g *Graph[N]) SimplePaths(from, to N) iter.Seq[[]N] {
	return func(yield func([]N) bool) {
		if _, ok := g.adj[from]; !ok {
			return
		}
		if _, ok := g.adj[to]; !ok {
			return
		}
		path := []N{from}
		next := []int{0}
		seen := map[N]bool{from: true}
		for len(path) > 0 {
			i := len(path) - 1
			n := path[i]
			if n == to || next[i] == len(g.adj[n]) {
				if n == to && !yield(slices.Clone(path)) {
					return
				}
				delete(seen, n)
				path = path[:i]
				next = next[:i]
				continue
			}
			child := g.adj[n][next[i]].to
			next[i]++
			if !seen[child] {
				seen[child] = true
				path = append(path, child)
				next = append(next, 0)
			}
		}
	}
}
