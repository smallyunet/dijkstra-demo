package dijkstra_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/smallyunet/dijkstra-demo"
)

func TestSimplePaths(t *testing.T) {
	g := dijkstra.New[int]()
	g.AddEdge(0, 0, 0)
	g.AddUndirectedEdge(0, 1, 1)
	g.AddEdge(1, 2, 1)
	g.AddEdge(0, 2, 3)
	g.AddEdge(0, 1, 2)
	seq := g.SimplePaths(0, 2)
	for path := range seq {
		path[0] = 99
		break
	}
	for range 2 {
		paths := slices.Collect(seq)
		if !reflect.DeepEqual(paths, [][]int{{0, 1, 2}, {0, 2}}) {
			t.Fatal(paths)
		}
		paths[0][0] = 42
		if paths[1][0] != 0 {
			t.Fatal("shared path storage")
		}
	}
	if got := slices.Collect(g.SimplePaths(1, 1)); !reflect.DeepEqual(got, [][]int{{1}}) {
		t.Fatal(got)
	}
	for _, pair := range [][2]int{{2, 0}, {3, 0}, {0, 3}} {
		for p := range g.SimplePaths(pair[0], pair[1]) {
			t.Fatal(p)
		}
	}
}
