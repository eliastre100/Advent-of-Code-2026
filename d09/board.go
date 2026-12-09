package main

import (
	"strings"
)

var (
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

type Board struct {
	cells [][]*Cell
}

func NewBoard(data string) *Board {
	b := &Board{}
	b.cells = Map(strings.Split(data, "\n"), func(y int, row string) []*Cell {
		return Map([]rune(row), func(x int, v rune) *Cell {
			return &Cell{
				V:     v,
				board: b,
				x:     x,
				y:     y,
			}
		})
	})
	return b
}

func (b *Board) At(x, y int) *Cell {
	if y < 0 || y >= len(b.cells) || x < 0 || x >= len(b.cells[y]) {
		return &Cell{V: '#', board: nil, x: x, y: y}
	}
	return b.cells[y][x]
}

func (b *Board) Fill() {
	cont := true
	for cont {
		cont = false

		for _, row := range b.cells {
			for _, cell := range row {
				if cell.V == '.' {
					fitting := cell.Options()
					if len(fitting) == 1 {
						cont = true
						cell.V = fitting[0]
					}
				}
			}
		}
	}
}

func (b *Board) TimeToPrint() int {
	d := 0
	for y, row := range b.cells {
		for x, cell := range row {
			d += durations[cell.V] * (1 + y + x*1000)
		}
	}
	return d
}

func (b *Board) String() string {
	str := ""
	for _, row := range b.cells {
		for _, cell := range row {
			str += string(cell.V)
		}
		str += "\n"
	}
	return str
}
