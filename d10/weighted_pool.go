package main

import "slices"

type WeightedPoolEvaluator[T any] func(T) int

type WeightedPool[T any] struct {
	elem []WeightedValue[T]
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
	p.elem = append(p.elem, WeightedValue[T]{
		V:      elem,
		weight: p.eval(elem),
	})
	slices.SortFunc(p.elem, func(a, b WeightedValue[T]) int {
		return a.weight - b.weight
	})
}

func (p *WeightedPool[T]) Pop() T {
	if len(p.elem) == 0 {
		var zero T
		return zero
	}

	v := p.elem[0].V
	p.elem = p.elem[1:]
	return v
}

func (p *WeightedPool[T]) isEmpty() bool {
	return len(p.elem) == 0
}
