package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxDepth = int(^uint(0) >> 1)

type Light struct {
	ID        int
	Neighbors []*Light
	Depth     int
}

type LightRegistry struct {
	Lights map[int]*Light
}

func NewLightRegistry(data []byte) (*LightRegistry, error) {
	registry := &LightRegistry{
		Lights: make(map[int]*Light),
	}

	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, "-", 2)

		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, err
		}
		l := registry.Light(id)

		for _, idStr := range strings.Split(parts[1], ",") {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				return nil, err
			}
			o := registry.Light(id)
			l.Neighbors = append(l.Neighbors, o)
			o.Neighbors = append(o.Neighbors, l)
		}
	}

	return registry, nil
}

func (r *LightRegistry) Edge() *Light {
	for _, l := range r.Lights {
		if len(l.Neighbors) < 4 {
			return l
		}
	}
	return nil
}

func (r *LightRegistry) Light(id int) *Light {
	if l, ok := r.Lights[id]; ok {
		return l
	}
	r.Lights[id] = &Light{ID: id, Depth: maxDepth, Neighbors: make([]*Light, 0)}
	return r.Lights[id]
}

func (r *LightRegistry) Highest() *Light {
	var l *Light

	for _, candid := range r.Lights {
		if l == nil || l.Depth < candid.Depth {
			l = candid
		}
	}
	return l
}

func (l *Light) Propagate(depth int) {
	if len(l.Neighbors) < 4 {
		depth = 0
	}
	if l.Depth <= depth {
		return
	}

	fmt.Printf("%d updated to depth %d\n", l.ID, depth)
	l.Depth = depth

	for _, n := range l.Neighbors {
		n.Propagate(depth + 1)
	}
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	registry, err := NewLightRegistry(data)
	if err != nil {
		panic(err)
	}

	registry.Edge().Propagate(0)
	h := registry.Highest()
	fmt.Printf("%+v %+v\n", h, registry.Light(1347))
}
