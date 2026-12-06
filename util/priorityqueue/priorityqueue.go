package priorityqueue

import "container/heap"

type Node[T any] struct {
	val      T
	priority int
}

type PriorityQueue[T any] []*Node[T]

func (p PriorityQueue[T]) Less(i, j int) bool { return p[i].priority < p[j].priority }
func (p PriorityQueue[T]) Len() int           { return len(p) }
func (p PriorityQueue[T]) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

func (p *PriorityQueue[T]) Push(v any) {
	*p = append(*p, v.(*Node[T]))
}

func (p *PriorityQueue[T]) Pop() any {
	old := *p
	n := len(old)
	val := old[n-1]
	*p = old[:n-1]
	old[n-1] = nil
	return val
}

func NewPriorityQueue[T any](list []*Node[T]) *PriorityQueue[T] {
	pq := PriorityQueue[T](list)
	heap.Init(&pq)
	return &pq
}
