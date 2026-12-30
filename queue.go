package dijkstra

// A typed binary min-heap avoids boxing each entry on push and pop.
// The insertion counter breaks ties without requiring ordered node IDs.
type entry[N comparable] struct {
	node  N
	cost  uint64
	order int
}
type queue[N comparable] []entry[N]

func (q queue[N]) less(i, j int) bool {
	if q[i].cost == q[j].cost {
		return q[i].order < q[j].order
	}
	return q[i].cost < q[j].cost
}

func (q *queue[N]) push(x entry[N]) {
	h := append(*q, x)
	for i := len(h) - 1; i > 0; {
		parent := (i - 1) / 2
		if !h.less(i, parent) {
			break
		}
		h[parent], h[i] = h[i], h[parent]
		i = parent
	}
	*q = h
}

func (q *queue[N]) pop() entry[N] {
	h := *q
	root := h[0]
	last := len(h) - 1
	h[0] = h[last]
	h[last] = entry[N]{}
	h = h[:last]
	for i := 0; i < len(h)/2; {
		child := 2*i + 1
		if child+1 < len(h) && h.less(child+1, child) {
			child++
		}
		if !h.less(child, i) {
			break
		}
		h[child], h[i] = h[i], h[child]
		i = child
	}
	*q = h
	return root
}
