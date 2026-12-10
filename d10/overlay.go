package main

type Overlay struct {
	v map[string]int
}

func NewOverlay() *Overlay {
	return &Overlay{make(map[string]int)}
}

func (o *Overlay) Get(key string) int {
	v, ok := o.v[key]
	if !ok {
		return MaxInt
	}
	return v
}

func (o *Overlay) Set(key string, value int) {
	o.v[key] = value
}
