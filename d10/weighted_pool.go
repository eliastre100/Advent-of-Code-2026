package main

import (
	"container/heap"
)

type weightedHeap[T any] []WeightedValue[T]

func (h weightedHeap[T]) Len() int           { return len(h) }
func (h weightedHeap[T]) Less(a, b int) bool { return h[a].weight < h[b].weight }
func (h weightedHeap[T]) Swap(a, b int)      { h[a], h[b] = h[b], h[a] }

func (h *weightedHeap[T]) Push(value any) {
	*h = append(*h, value.(WeightedValue[T]))
}

func (h *weightedHeap[T]) Pop() any {
	items := *h
	last := len(items) - 1
	value := items[last]
	*h = items[:last]
	return value
}

type WeightedPoolEvaluator[T any] func(T) int

type WeightedPool[T any] struct {
	elem weightedHeap[T]
	eval WeightedPoolEvaluator[T]
}

type WeightedValue[T any] struct {
	V      T
	weight int
}

func NewWeightedPool[T any](eval WeightedPoolEvaluator[T]) *WeightedPool[T] {
	return &WeightedPool[T]{
		eval: eval,
	}
}

func (p *WeightedPool[T]) Push(elem T) {
	heap.Push(&p.elem, WeightedValue[T]{V: elem, weight: p.eval(elem)})
}

func (p *WeightedPool[T]) Pop() T {
	if len(p.elem) == 0 {
		var zero T
		return zero
	}

	return heap.Pop(&p.elem).(WeightedValue[T]).V
}

func (p *WeightedPool[T]) isEmpty() bool {
	return len(p.elem) == 0
}
