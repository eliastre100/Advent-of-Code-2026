package main

import (
	"os"
	"strings"
)

type Position struct {
	x int
	y int
}

type Map struct {
	Robots    []*Position
	Harbors   []Position
	positions [][]bool
}

type Fifo[T any] struct {
	elems []T
}

func NewFifo[T any]() *Fifo[T] {
	return &Fifo[T]{[]T{}}
}

func (f *Fifo[T]) Push(x T) {
	f.elems = append(f.elems, x)
}

func (f *Fifo[T]) Pop() (T, bool) {
	if len(f.elems) == 0 {
		var zero T
		return zero, false
	}
	e := f.elems[len(f.elems)-1]
	f.elems = f.elems[:len(f.elems)-1]
	return e, true
}

func NewMap() *Map {
	return &Map{
		Robots:    []*Position{},
		Harbors:   []Position{},
		positions: [][]bool{},
	}
}

func (m *Map) isAccessible(x int, y int) bool {
	if y < 0 || y >= len(m.positions) || x < 0 || x >= len(m.positions[y]) {
		return false
	}
	return m.positions[y][x]
}

func (m *Map) TimeToSafe() int {
	total := 0
	for _, pos := range m.Robots {
		total += TimeToSafe(m, Position{pos.x, pos.y})
	}
	return total
}

func NewOverlay(width, height int) [][]int {
	o := make([][]int, height)
	for i := range o {
		o[i] = make([]int, width)
		for j := range o[i] {
			o[i][j] = -1
		}
	}
	return o
}

func ValueAt(o [][]int, x int, y int) int {
	if y < 0 || y >= len(o) || x < 0 || x >= len(o[y]) {
		return 0
	}
	return o[y][x]
}

type Candidate struct {
	Distance int
	Position Position
}

var neigbors = []struct {
	x int
	y int
}{
	{-1, 0},
	{1, 0},
	{0, -1},
	{0, 1},
}

const MaxInt = int(^uint(0) >> 1)

func TimeToSafe(m *Map, start Position) int {
	o := NewOverlay(len(m.positions[0]), len(m.positions))
	fifo := NewFifo[Candidate]()
	fifo.Push(Candidate{Distance: 0, Position: start})

	for cand, ok := fifo.Pop(); ok; cand, ok = fifo.Pop() {
		current := ValueAt(o, cand.Position.x, cand.Position.y)
		if current == -1 || current > cand.Distance {
			o[cand.Position.y][cand.Position.x] = cand.Distance

			for _, dir := range neigbors {
				x := cand.Position.x + dir.x
				y := cand.Position.y + dir.y
				if m.isAccessible(x, y) {
					fifo.Push(Candidate{
						Distance: cand.Distance + 1,
						Position: Position{
							x: x,
							y: y,
						},
					})
				}
			}
		}
	}

	min := MaxInt
	for _, harbor := range m.Harbors {
		harborDistance := o[harbor.y][harbor.x]
		if harborDistance < min && harborDistance != -1 {
			min = harborDistance
		}
	}
	return min
}

func extractMaps(data string) []*Map {
	m := NewMap()
	maps := []*Map{m}
	for _, line := range strings.Split(data, "\n") {
		if line == "" {
			m = NewMap()
			maps = append(maps, m)
			continue
		}

		var row []bool
		y := len(m.positions)
		for x, cell := range line {
			if cell == '#' {
				row = append(row, false)
			} else {
				row = append(row, true)
			}
			if cell == '@' {
				m.Robots = append(m.Robots, &Position{x: x, y: y})
			} else if cell == 'S' {
				m.Harbors = append(m.Harbors, Position{x: x, y: y})
			}
		}
		m.positions = append(m.positions, row)
	}
	return maps
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	total := 1
	maps := extractMaps(string(data))
	for _, m := range maps {
		total *= m.TimeToSafe()
	}
	println(total)
}
