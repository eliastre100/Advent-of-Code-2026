package main

import (
	"fmt"
	"os"
	"strings"
)

type Tree struct {
	X int
	Y int
}

type Map struct {
	trees       []*Tree
	coordinates map[int]map[int]*Tree
	maxHeight   int
}

func NewMap() *Map {
	return &Map{
		trees:       make([]*Tree, 0),
		coordinates: make(map[int]map[int]*Tree),
		maxHeight:   0,
	}
}

func (m *Map) Add(tree *Tree) {
	m.trees = append(m.trees, tree)
	if m.coordinates[tree.Y] == nil {
		m.coordinates[tree.Y] = make(map[int]*Tree)
	}
	m.coordinates[tree.Y][tree.X] = tree
	if tree.Y > m.maxHeight {
		m.maxHeight = tree.Y
	}
}

func (m *Map) Find(x int, y int) *Tree {
	if m.coordinates[y] == nil {
		return nil
	}
	return m.coordinates[y][x]
}

func (m *Map) SquareCount() int {
	count := 0
	for _, tree := range m.trees {
		for _, edge := range m.coordinates[tree.Y] {
			if edge.X <= tree.X {
				continue
			}

			dist := edge.X - tree.X
			bl := m.Find(tree.X, tree.Y+dist)
			br := m.Find(edge.X, edge.Y+dist)
			if bl != nil && br != nil {
				count += 1
			}
		}
	}
	return count
}

func (m *Map) SquareCountRotate() int {
	count := 0
	for _, tree := range m.trees {
		for y := tree.Y; y <= m.maxHeight; y++ {
			for _, edge := range m.coordinates[y] {
				if edge.X <= tree.X {
					continue
				}

				distX := edge.X - tree.X
				distY := edge.Y - tree.Y
				bl := m.Find(tree.X-distY, tree.Y+distX)
				if bl != nil {
					br := m.Find(bl.X+distX, bl.Y+distY)
					if br != nil {
						count += 1
					}
				}
			}
		}
	}
	return count
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	m := NewMap()
	for i, row := range strings.Split(string(data), "\n") {
		for j, cell := range row {
			if cell == '#' {
				m.Add(&Tree{X: j, Y: i})
			}
		}
	}

	fmt.Printf("%v\n", m.SquareCount())
	fmt.Printf("%v\n", m.SquareCountRotate())
}
