package main

type Fifo[T any] struct {
	elems []T
}

func NewFifo[T any]() *Fifo[T] {
	return &Fifo[T]{[]T{}}
}

func (f *Fifo[T]) IsEmpty() bool {
	return len(f.elems) == 0
}

func (f *Fifo[T]) Push(x T) {
	f.elems = append(f.elems, x)
}

func (f *Fifo[T]) Pop() (T, bool) {
	if len(f.elems) == 0 {
		var zero T
		return zero, false
	}
	e := f.elems[0]
	f.elems = f.elems[1:]
	return e, true
}
