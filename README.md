# dijkstra

[![Go tests](https://github.com/smallyunet/dijkstra-demo/actions/workflows/ci.yml/badge.svg)](https://github.com/smallyunet/dijkstra-demo/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/smallyunet/dijkstra-demo.svg)](https://pkg.go.dev/github.com/smallyunet/dijkstra-demo)

Find minimum-cost routes in directed or undirected graphs with Go 1.23+ and
the standard library. Use your own node IDs, such as strings, integers, or
coordinate structs. Weights are non-negative `int64` values.

## Install

```sh
go get github.com/smallyunet/dijkstra-demo@latest
```

## Find a route

The direct route from A to C costs 9. Going through B costs 5.

```go
package main

import (
    "fmt"
    "log"

    "github.com/smallyunet/dijkstra-demo"
)

func main() {
    g := dijkstra.New[string]()
    g.AddEdge("A", "C", 9)
    g.AddEdge("A", "B", 2)
    g.AddEdge("B", "C", 3)

    path, err := g.ShortestPath("A", "C")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(path.Nodes, path.Cost) // [A B C] 5
}
```

`AddEdge` creates both endpoints. Use `AddUndirectedEdge` to set both
directions, or `AddNode` for an isolated node. Setting an existing edge
replaces its weight and preserves insertion order. Check the returned
error when weights come from input.

## Choose a query

| Goal | Call | Result |
| --- | --- | --- |
| One destination | `g.ShortestPath("A", "C")` | One path and its total cost |
| Many destinations | `g.ShortestPaths("A")` | A snapshot with `DistanceTo` and `PathTo` |
| Avoid a node | `g.Without("B").ShortestPath("A", "C")` | The direct route at cost 9 |
| Explore alternatives | `g.SimplePaths("A", "C")` | A lazy sequence in depth-first order |

Reuse a tree when the source stays the same. Later graph edits leave the
snapshot intact.

```go
tree, err := g.ShortestPaths("A")
if err != nil {
    log.Fatal(err)
}
for _, dst := range []string{"B", "C"} {
    cost, err := tree.DistanceTo(dst)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(dst, cost)
}
```

Simple paths never repeat a node. DFS ignores weights, so the first path
may be expensive. The number of paths can grow factorially. Break early
when possible. Each yielded slice is yours to keep.

```go
for nodes := range g.SimplePaths("A", "C") {
    fmt.Println(nodes)
    if len(nodes) == 2 {
        break
    }
}
```

## Behavior and limits

- Node IDs must work as Go map keys and equal themselves. Avoid NaN keys.
- A known node reaches itself at cost zero. Zero-weight edges are valid.
  For equal costs the first route discovered wins. Neighbors are visited
  in insertion order and the queue breaks ties in enqueue order.
- `ErrNegativeWeight` leaves the graph unchanged. Shortest-path queries
  distinguish `ErrNodeNotFound` (unknown endpoint), `ErrNoPath` (disconnected)
  and `ErrOverflow` (minimum cost above `math.MaxInt64`). Use `errors.Is`.
  DFS yields nothing for missing or disconnected endpoints.
- Concurrent reads are safe. Synchronize writes with all reads and iterations.
  The zero value works. Use `g.Without()` to clone a graph.
- Dijkstra uses a binary min-heap with stale entries and predecessor links.
  Worst-case time is O((V + E) log(V + 1)) and auxiliary space is O(V + E).
  A single-target search stops when the destination is settled.
  Tree distance lookup takes expected O(1) time. Reconstructing a path takes
  time proportional to its length.

## Migrating from the original demo

This is a breaking change from [the untagged demo](https://github.com/smallyunet/dijkstra-demo/tree/a6a8b77).
Update imports from `github.com/smallyunet/dijkstrademo` to the install path above.

- Replace `Address` with your own ID type, for example `[20]byte`. Handle
  Base58 or text encoding in the application.
- Replace `sync.Map` and `EdgeId` with `AddNode` and `AddEdge(a, b, weight)`.
  Apply the previous blacklist with `g.Without(blocked...)`.
- The old pair queries searched from the second argument to the first.
  To preserve that direction, replace `GetShortPathTree(x, y)` with
  `ShortestPath(y, x)` or `SimplePaths(y, x)`. Returned paths start at the
  source. Handle query errors explicitly. Sort collected DFS results yourself
  if you need hop order.

## Contributing

Include a focused regression test for bug fixes. The suite checks random
graphs against Floyd–Warshall and runs the [examples](example_test.go).

```sh
gofmt -w *.go
go vet ./...
go test -race -cover ./...
go test -bench=. -benchmem ./...
```

[MIT License](LICENSE)
