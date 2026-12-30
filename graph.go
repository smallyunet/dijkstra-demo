// Package dijkstra finds shortest paths and enumerates simple paths in
// non-negatively weighted graphs. Node IDs must be valid, reflexive map keys.
package dijkstra

import "errors"

var (
	// ErrNegativeWeight indicates an invalid edge weight.
	ErrNegativeWeight = errors.New("dijkstra: negative edge weight")
	// ErrNodeNotFound indicates a missing or excluded endpoint.
	ErrNodeNotFound = errors.New("dijkstra: node not found")
	// ErrNoPath indicates that both endpoints exist but no path connects them.
	ErrNoPath = errors.New("dijkstra: no path")
	// ErrOverflow indicates that the minimum cost exceeds math.MaxInt64.
	ErrOverflow = errors.New("dijkstra: distance exceeds int64")
)

// Graph is a directed graph. Its zero value is ready to use.
// Queries may run concurrently provided no goroutine modifies the graph.
// Do not copy a Graph after first use.
type Graph[N comparable] struct {
	adj       map[N][]edge[N]
	positions map[[2]N]int
}

type edge[N comparable] struct {
	to     N
	weight int64
}

// New returns an empty graph.
func New[N comparable]() *Graph[N] { return &Graph[N]{} }

// AddNode adds an isolated node if it does not already exist.
func (g *Graph[N]) AddNode(n N) {
	if g.adj == nil {
		g.adj = make(map[N][]edge[N])
	}
	if _, ok := g.adj[n]; !ok {
		g.adj[n] = nil
	}
}

// AddEdge sets the weight of from → to, creating either endpoint as needed.
// Updating an edge preserves its traversal order. Negative weights leave g unchanged.
func (g *Graph[N]) AddEdge(from, to N, weight int64) error {
	if weight < 0 {
		return ErrNegativeWeight
	}
	g.AddNode(from)
	g.AddNode(to)
	if g.positions == nil {
		g.positions = make(map[[2]N]int)
	}
	key := [2]N{from, to}
	if i, ok := g.positions[key]; ok {
		g.adj[from][i].weight = weight
	} else {
		g.positions[key] = len(g.adj[from])
		g.adj[from] = append(g.adj[from], edge[N]{to, weight})
	}
	return nil
}

// AddUndirectedEdge sets both directions to the same weight.
func (g *Graph[N]) AddUndirectedEdge(a, b N, weight int64) error {
	if err := g.AddEdge(a, b, weight); err != nil {
		return err
	}
	return g.AddEdge(b, a, weight)
}

// Without returns an independent copy excluding nodes and all incident edges.
func (g *Graph[N]) Without(nodes ...N) *Graph[N] {
	skip := make(map[N]bool, len(nodes))
	for _, n := range nodes {
		skip[n] = true
	}
	out := New[N]()
	for n, edges := range g.adj {
		if skip[n] {
			continue
		}
		out.AddNode(n)
		for _, e := range edges {
			if !skip[e.to] {
				out.AddEdge(n, e.to, e.weight)
			}
		}
	}
	return out
}
