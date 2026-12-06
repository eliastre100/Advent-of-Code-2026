package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxDepth = int(^uint(0) >> 1)

type Position struct {
	X int
	Y int
}

type Light struct {
	ID        int
	Neighbors []*Light
	Depth     int
	Position  *Position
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
		if len(l.Neighbors) == 2 {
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

	l.Depth = depth

	for _, n := range l.Neighbors {
		n.Propagate(depth + 1)
	}
}

func (l *Light) DiscoverLocations(X int, Y int) {
	if l.Position != nil {
		return
	}
	l.Position = &Position{X: X, Y: Y}

	for _, n := range l.Neighbors {
		if n.Position == nil {

		}
	}
}

func CoordinateLights(tl *Light) {
	var row []*Light

	head := tl
	x := 0
	for {
		head.Position = &Position{X: x, Y: 0}
		row = append(row, head)
		x += 1
		if len(head.Neighbors) == 2 && head != tl {
			break // We are done making the first row
		}
		for _, n := range head.Neighbors {
			if len(n.Neighbors) < 4 && n.Position == nil {
				head = n
				break // We set the X position to the next left neighbor
			}
		}
	}

	for {
		if len(row) == 0 {
			return
		}
		workRow := row
		row = make([]*Light, 0, len(row))
		for _, head := range workRow {
			for _, n := range head.Neighbors {
				if n.Position == nil {
					n.Position = &Position{X: head.Position.X, Y: head.Position.Y + 1}
					row = append(row, n)
				}
			}
		}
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

	edge := registry.Edge()
	edge.Propagate(0)
	h := registry.Highest()
	fmt.Printf("%d\n", h.ID)

	CoordinateLights(edge)
	l1 := registry.Light(1)
	expL1 := Position{X: 47, Y: 30} // Position{X: 11, Y: 20} // 47,30 on input
	trans := Position{X: l1.Position.X - expL1.X, Y: l1.Position.Y - expL1.Y}

	l7 := registry.Light(2026)
	actl7 := Position{X: l7.Position.X - trans.X, Y: l7.Position.Y - trans.Y}
	fmt.Printf("%+v\n", actl7)
}
