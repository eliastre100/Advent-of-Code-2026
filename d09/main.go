package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

type Direction int8

const (
	Up Direction = iota
	Down
	Left
	Right
)

var (
	directions = map[rune][]Direction{
		'#': {},
		'.': {Up, Down, Left, Right},
		'|': {Up, Down},
		'-': {Left, Right},
		'F': {Right, Down},
		'7': {Left, Down},
		'L': {Up, Right},
		'J': {Up, Left},
	}

	durations = map[rune]int{
		'.': 0,
		'#': 0,
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
)

func init() {
	for _, d := range directions {
		slices.Sort(d)
	}
}

func Map[T, U any](slice []T, f func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = f(v)
	}
	return result
}

type Board struct {
	cells [][]rune
}

func NewBoard(data string) *Board {
	return &Board{
		cells: Map(strings.Split(data, "\n"), func(row string) []rune {
			return []rune(row)
		}),
	}
}

func (b *Board) Fill() bool {
	update := false
	for y, row := range b.cells {
		for x, cell := range row {
			if cell == '.' {
				cand := b.candidates(x, y)
				if len(cand) == 1 {
					b.cells[y][x] = cand[0]
					update = true
				}
			}
		}
	}
	return update
}

func (b *Board) candidates(x, y int) []rune {
	// Add a forced connection to canConnect to check if there is a forced symbol before checking for potential candidates
	var allowedConnections []Direction
	var forcedConnections []Direction

	for dir, possibility := range map[Direction]ConnectionPossibility{
		Up:    b.canConnect(x, y-1, Down),
		Down:  b.canConnect(x, y+1, Up),
		Left:  b.canConnect(x-1, y, Right),
		Right: b.canConnect(x+1, y, Left),
	} {
		if possibility.Allowed {
			allowedConnections = append(allowedConnections, dir)
			if possibility.Forced {
				forcedConnections = append(forcedConnections, dir)
			}
		}
	}

	for cell, links := range directions {
		if cell != '#' { // # can never be forced by connection, only by lack of
			if slices.Equal(links, forcedConnections) {
				return []rune{cell}
			}
		}
	}

	var candidates []rune
	for cell, links := range directions {
		if cell == '.' {
			continue
		}
		if slices.Equal(links, allowedConnections) {
			candidates = append(candidates, cell)
		}
	}
	return candidates
}

type ConnectionPossibility struct {
	Allowed bool
	Forced  bool
}

// canConnect returns if the available connection is possible, and if it is forced
func (b *Board) canConnect(x, y int, direction Direction) ConnectionPossibility {
	cell := b.At(x, y)

	return ConnectionPossibility{
		Allowed: slices.Contains(directions[cell], direction),
		Forced:  cell != '.',
	}
}

func (b *Board) At(x, y int) rune {
	if y < 0 || y >= len(b.cells) || x < 0 || x >= len(b.cells[y]) {
		return '#'
	}
	return b.cells[y][x]
}

func (b *Board) TimeToPrint() int {
	d := 0
	for y, row := range b.cells {
		for x, cell := range row {
			d += durations[cell] * (1 + y + x*1000)
		}
	}
	return d
}

func (b *Board) String() string {
	str := ""
	for _, row := range b.cells {
		for _, cell := range row {
			str += string(cell) + " "
		}
		str += "\n"
	}
	return str
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	board := NewBoard(string(data))
	for board.Fill() {
	}
	fmt.Printf("%s\n", board)
	fmt.Printf("%d\n", board.TimeToPrint())
}
