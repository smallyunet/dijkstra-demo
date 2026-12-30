package dijkstra_test

import (
	"fmt"
	"log"

	"github.com/smallyunet/dijkstra-demo"
)

func ExampleGraph_ShortestPath() {
	g := dijkstra.New[string]()
	g.AddEdge("A", "C", 9)
	g.AddEdge("A", "B", 2)
	g.AddEdge("B", "C", 3)

	path, err := g.ShortestPath("A", "C")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(path.Nodes, path.Cost)
	// Output: [A B C] 5
}

func ExampleGraph_SimplePaths() {
	g := dijkstra.New[int]()
	g.AddEdge(1, 2, 4)
	g.AddEdge(2, 3, 2)
	g.AddEdge(1, 3, 1)
	for path := range g.SimplePaths(1, 3) {
		fmt.Println(path)
	}
	// Output:
	// [1 2 3]
	// [1 3]
}
