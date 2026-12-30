package dijkstra

import (
	"math"
	"slices"
)

// Path contains nodes in source-to-destination order and their total edge cost.
type Path[N comparable] struct {
	Nodes []N
	Cost  int64
}

// ShortestPath returns one minimum-cost path. Equal costs favor the first
// discovered route. See [Tree.PathTo] for possible errors.
func (g *Graph[N]) ShortestPath(from, to N) (Path[N], error) {
	if _, ok := g.adj[to]; !ok {
		return Path[N]{}, ErrNodeNotFound
	}
	tree, err := g.search(from, &to)
	if err != nil {
		return Path[N]{}, err
	}
	return tree.PathTo(to)
}

// Tree holds a snapshot of shortest paths from one source.
type Tree[N comparable] struct {
	source N
	dist   map[N]uint64
	prev   map[N]N
}

// ShortestPaths computes a reusable tree or returns ErrNodeNotFound for an
// unknown source. Later changes to the graph do not affect the tree.
func (g *Graph[N]) ShortestPaths(from N) (*Tree[N], error) {
	return g.search(from, nil)
}

// DistanceTo returns the minimum cost or ErrNodeNotFound, ErrNoPath or ErrOverflow.
func (t *Tree[N]) DistanceTo(to N) (int64, error) {
	d, ok := t.dist[to]
	switch {
	case !ok:
		return 0, ErrNodeNotFound
	case d == unreachable:
		return 0, ErrNoPath
	case d == overflow:
		return 0, ErrOverflow
	default:
		return int64(d), nil
	}
}

// PathTo returns a fresh path or the same error as [Tree.DistanceTo].
func (t *Tree[N]) PathTo(to N) (Path[N], error) {
	cost, err := t.DistanceTo(to)
	if err != nil {
		return Path[N]{}, err
	}
	nodes := []N{to}
	for to != t.source {
		to = t.prev[to]
		nodes = append(nodes, to)
	}
	slices.Reverse(nodes)
	return Path[N]{nodes, cost}, nil
}

// Saturate at one beyond MaxInt64. Propagating that value distinguishes
// reachable but unrepresentable distances from disconnected nodes.
const (
	overflow    uint64 = math.MaxInt64 + 1
	unreachable uint64 = math.MaxUint64
)

func (g *Graph[N]) search(from N, target *N) (*Tree[N], error) {
	if _, ok := g.adj[from]; !ok {
		return nil, ErrNodeNotFound
	}
	t := &Tree[N]{source: from, prev: make(map[N]N)}
	if target == nil {
		// A reusable snapshot must recognize even disconnected nodes.
		t.dist = make(map[N]uint64, len(g.adj))
		for n := range g.adj {
			t.dist[n] = unreachable
		}
	} else {
		t.dist = map[N]uint64{*target: unreachable}
	}
	t.dist[from] = 0
	q := queue[N]{{node: from}}
	order := 0
	for len(q) > 0 {
		cur := q.pop()
		if cur.cost != t.dist[cur.node] {
			continue
		}
		if target != nil && cur.node == *target {
			break
		}
		for _, e := range g.adj[cur.node] {
			cost := min(overflow, cur.cost+uint64(e.weight))
			if old, seen := t.dist[e.to]; seen && cost >= old {
				continue
			}
			t.dist[e.to] = cost
			t.prev[e.to] = cur.node
			order++
			q.push(entry[N]{e.to, cost, order})
		}
	}
	return t, nil
}
