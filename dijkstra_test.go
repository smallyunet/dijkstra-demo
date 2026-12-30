package dijkstra_test

import (
	"math"
	"math/rand"
	"slices"
	"sync"
	"testing"

	"github.com/smallyunet/dijkstra-demo"
)

func TestGraph(t *testing.T) {
	type point struct{ X, Y int }
	a, b, c := point{}, point{1, 0}, point{2, 0}
	var g dijkstra.Graph[point]
	if err := g.AddUndirectedEdge(a, b, -1); err != dijkstra.ErrNegativeWeight {
		t.Fatal(err)
	}
	if _, err := g.ShortestPaths(a); err != dijkstra.ErrNodeNotFound {
		t.Fatal(err)
	}
	g.AddNode(a)
	if p, err := g.ShortestPath(a, a); err != nil || p.Cost != 0 || !slices.Equal(p.Nodes, []point{a}) {
		t.Fatal(p, err)
	}
	if _, err := g.ShortestPath(a, c); err != dijkstra.ErrNodeNotFound {
		t.Fatal(err)
	}
	g.AddUndirectedEdge(b, a, 2)
	g.AddEdge(b, c, 0)
	g.AddEdge(a, c, 5)
	tree, err := g.ShortestPaths(a)
	if err != nil {
		t.Fatal(err)
	}
	copyGraph := g.Without(b)
	g.AddEdge(a, c, 1)
	g.AddEdge(a, c, -1)
	p, err := tree.PathTo(c)
	if err != nil || p.Cost != 2 || !slices.Equal(p.Nodes, []point{a, b, c}) {
		t.Fatal(p, err)
	}
	p.Nodes[0] = b
	if p, err := tree.PathTo(c); err != nil || p.Nodes[0] != a {
		t.Fatal(p, err)
	}
	if p, err := g.ShortestPath(a, c); err != nil || p.Cost != 1 {
		t.Fatal(p, err)
	}
	if p, err := copyGraph.ShortestPath(a, c); err != nil || p.Cost != 5 {
		t.Fatal(p, err)
	}
	if _, err := copyGraph.ShortestPath(b, a); err != dijkstra.ErrNodeNotFound {
		t.Fatal(err)
	}
	if _, err := g.ShortestPath(c, a); err != dijkstra.ErrNoPath {
		t.Fatal(err)
	}
	if _, err := tree.DistanceTo(point{9, 9}); err != dijkstra.ErrNodeNotFound {
		t.Fatal(err)
	}
}

func TestOverflow(t *testing.T) {
	g := dijkstra.New[int]()
	g.AddEdge(0, 1, math.MaxInt64)
	g.AddEdge(1, 2, 1)
	g.AddEdge(2, 3, math.MaxInt64)
	g.AddEdge(1, 4, 0)
	g.AddEdge(4, 2, 0)
	if p, err := g.ShortestPath(0, 2); err != nil || p.Cost != math.MaxInt64 {
		t.Fatal(p, err)
	}
	g.AddEdge(3, 5, math.MaxInt64)
	if _, err := g.ShortestPath(0, 5); err != dijkstra.ErrOverflow {
		t.Fatal(err)
	}
}

// Compare every pair against an independent Floyd-Warshall implementation.
func TestRandomGraphs(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	const n = 12
	const inf = 1 << 30
	for trial := 0; trial < 100; trial++ {
		g := dijkstra.New[int]()
		var dist, weight [n][n]int64
		for i := range n {
			g.AddNode(i)
			for j := range n {
				if i == j {
					continue
				}
				dist[i][j] = inf
				if rng.Intn(4) == 0 {
					dist[i][j] = rng.Int63n(10)
					g.AddEdge(i, j, dist[i][j])
				}
			}
		}
		weight = dist
		for k := range n {
			for i := range n {
				for j := range n {
					dist[i][j] = min(dist[i][j], dist[i][k]+dist[k][j])
				}
			}
		}
		for i := range n {
			tree, err := g.ShortestPaths(i)
			if err != nil {
				t.Fatal(err)
			}
			for j, want := range dist[i] {
				p, err := g.ShortestPath(i, j)
				d, treeErr := tree.DistanceTo(j)
				if want == inf {
					if err != dijkstra.ErrNoPath || treeErr != err {
						t.Fatal(i, j, p, err, treeErr)
					}
					continue
				}
				if err != nil || treeErr != nil || d != want || p.Cost != want || len(p.Nodes) == 0 || p.Nodes[0] != i || p.Nodes[len(p.Nodes)-1] != j {
					t.Fatalf("trial %d, %d -> %d: want %d, got %v (%v), tree %d (%v)", trial, i, j, want, p, err, d, treeErr)
				}
				var sum int64
				for k := 1; k < len(p.Nodes); k++ {
					sum += weight[p.Nodes[k-1]][p.Nodes[k]]
				}
				if sum != want {
					t.Fatal(p, sum)
				}
			}
		}
	}
}

func TestConcurrentTies(t *testing.T) {
	g := dijkstra.New[int]()
	for _, i := range []int{2, 1} {
		g.AddEdge(0, i, 1)
		g.AddEdge(i, 3, 1)
	}
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := g.ShortestPath(0, 3)
			if err != nil || !slices.Equal(p.Nodes, []int{0, 2, 3}) || len(slices.Collect(g.SimplePaths(0, 3))) != 2 {
				t.Error(p, err)
			}
		}()
	}
	wg.Wait()
}

func BenchmarkShortestPath(b *testing.B) {
	g := dijkstra.New[int]()
	for i := range 10000 {
		g.AddEdge(i, i+1, 1)
		if i+10 <= 10000 {
			g.AddEdge(i, i+10, 5)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if p, err := g.ShortestPath(0, 10000); err != nil || p.Cost != 5000 {
			b.Fatal(p.Cost, err)
		}
	}
}
