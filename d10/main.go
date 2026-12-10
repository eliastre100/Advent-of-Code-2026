package main

import (
	"os"
	"slices"
	"strings"
)

type Position struct {
	x int
	y int
}

/*
func (m *Map) TimeToSafeBroadcast() int {
	return TimeToSafe(m, m.Robots, func(m *Map, o *Overlay) int {
		key := Candidate{Positions: m.Harbors}.Key()
		return o.Get(key)
	})
}

var neigbors = []struct {
	x int
	y int
}{
	{-1, 0},
	{1, 0},
	{0, -1},
	{0, 1},
}*/

const MaxInt = int(^uint(0) >> 1)

/*
func TimeToSafe(m *Map, start []Position, evaluator func(*Map, *Overlay) int) int {
	o := NewOverlay()
	fifo := NewFifo[Candidate]()
	fifo.Push(Candidate{Distance: 0, Positions: start})

	for cand, ok := fifo.Pop(); ok; cand, ok = fifo.Pop() {
		current := o.Get(cand.Key())
		if current > cand.Distance {
			o.Set(cand.Key(), cand.Distance)
			if cand.isSafe(m) {
				println("safe!")
				return cand.Distance
			}

			for _, dir := range neigbors {
				moved := false
				var newPos []Position
				for _, pos := range cand.Positions {
					p := Position{pos.x + dir.x, pos.y + dir.y}
					if m.isAccessible(p.x, p.y) {
						newPos = append(newPos, p)
						moved = true
					} else {
						newPos = append(newPos, pos)
					}
				}

				if moved {
					newCand := Candidate{
						Distance:  cand.Distance + 1,
						Positions: newPos,
					}
					newCandCurrentDistance := o.Get(newCand.Key())
					if newCandCurrentDistance > newCand.Distance {
						fifo.Push(newCand)
					}
				}
			}
		}
	}

	return evaluator(m, o)
}*/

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
				m.Robots = append(m.Robots, Position{x: x, y: y})
			} else if cell == 'S' {
				m.Harbors = append(m.Harbors, Position{x: x, y: y})
			}
		}
		m.positions = append(m.positions, row)
	}
	for _, m := range maps {
		m.computeDistances()
	}
	return maps
}

func totalTimeRobots(m *Map) int {
	total := 0
	for _, robot := range m.Robots {
		total += m.Distance(robot.x, robot.y)
	}
	return total
}

func timeBroadcast(m *Map) int {
	wp := NewWeightedPool(func(candidate Candidate) int {
		further := slices.MaxFunc(candidate.Positions, func(a, b Position) int {
			return m.Distance(a.x, a.y) - m.Distance(b.x, b.y)
		})
		return m.Distance(further.x, further.y) + candidate.Distance
	})
	wp.Push(Candidate{Positions: m.Robots, Distance: 0})
	o := NewOverlay()
	o.Set(Candidate{Positions: m.Robots, Distance: 0}.Key(), 0)

	for !wp.isEmpty() {
		node := wp.Pop()
		if node.Distance > o.Get(node.Key()) {
			continue
		}

		if m.isSafe(node.Positions) {
			return node.Distance
		}

		for _, neighbor := range neighbors {
			push := false
			var nextPos []Position
			for _, pos := range node.Positions {
				if m.isAccessible(pos.x+neighbor.x, pos.y+neighbor.y) {
					push = true
					nextPos = append(nextPos, Position{pos.x + neighbor.x, pos.y + neighbor.y})
				} else {
					nextPos = append(nextPos, pos)
				}
			}

			nextNode := Candidate{Distance: node.Distance + 1, Positions: nextPos}
			if push && o.Get(nextNode.Key()) > nextNode.Distance {
				o.Set(nextNode.Key(), nextNode.Distance)
				wp.Push(nextNode)
			}
		}
	}
	return -1
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	totalIndividual := 1
	totalBroadcast := 1
	maps := extractMaps(string(data))
	for _, m := range maps {
		t := timeBroadcast(m)
		totalIndividual *= totalTimeRobots(m)
		totalBroadcast *= t
	}
	println(totalIndividual)
	println(totalBroadcast)
}
