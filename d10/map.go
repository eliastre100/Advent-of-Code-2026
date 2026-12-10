package main

type Map struct {
	Robots  []Position
	Harbors []Position

	distances map[Position]int
	positions [][]bool
}

func NewMap() *Map {
	return &Map{
		Robots:    []Position{},
		Harbors:   []Position{},
		positions: [][]bool{},
		distances: make(map[Position]int),
	}
}

func (m *Map) isAccessible(x int, y int) bool {
	if y < 0 || y >= len(m.positions) || x < 0 || x >= len(m.positions[y]) {
		return false
	}
	return m.positions[y][x]
}

func (m *Map) Distance(x int, y int) int {
	d, ok := m.distances[Position{x, y}]
	if !ok {
		return MaxInt
	}
	return d
}

func (m *Map) setDistance(x int, y int, distance int) {
	m.distances[Position{x: x, y: y}] = distance
}

type DistanceCandidate struct {
	Position Position
	Distance int
}

var neighbors = []struct {
	x int
	y int
}{
	{x: 0, y: -1},
	{x: 0, y: 1},
	{x: -1, y: 0},
	{x: 1, y: 0},
}

func (m *Map) computeDistances() {
	for _, h := range m.Harbors {
		fifo := NewFifo[DistanceCandidate]()
		fifo.Push(DistanceCandidate{Distance: 0, Position: h})
		m.setDistance(h.x, h.y, 0)

		for !fifo.IsEmpty() {
			node, _ := fifo.Pop()
			for _, neighbor := range neighbors {
				pos := Position{x: node.Position.x + neighbor.x, y: node.Position.y + neighbor.y}
				if m.isAccessible(pos.x, pos.y) && m.Distance(pos.x, pos.y) > node.Distance+1 {
					m.setDistance(pos.x, pos.y, node.Distance+1)
					fifo.Push(DistanceCandidate{Position: pos, Distance: node.Distance + 1})
				}
			}
		}
	}
}

func (m *Map) isSafe(positions []Position) bool {
	for _, pos := range positions {
		safe := false
		for _, harbor := range m.Harbors {
			if harbor == pos {
				safe = true
				break
			}
		}
		if !safe {
			return false
		}
	}
	return true
}
