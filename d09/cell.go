package main

type opening uint8

const (
	top opening = 1 << iota
	bottom
	left
	right
)

var ports = map[rune]opening{
	'-': left | right,
	'|': top | bottom,
	'F': right | bottom,
	'7': left | bottom,
	'L': right | top,
	'J': left | top,
	'#': 0,
}

type Cell struct {
	V     rune
	board *Board
	x     int
	y     int
}

var CellValues = []rune{
	'-', '|', 'F', '7', 'L', 'J',
}

func (cell *Cell) Options() []rune {
	var options []rune
	for _, option := range CellValues {
		if cell.Fit(option) {
			options = append(options, option)
		}
	}
	return options
}

var neighbors = []struct {
	x, y      int
	out, back opening
}{
	{-1, 0, left, right},
	{1, 0, right, left},
	{0, -1, top, bottom},
	{0, 1, bottom, top},
}

func (cell *Cell) Fit(v rune) bool {
	for _, neighbor := range neighbors {
		other := cell.board.At(cell.x+neighbor.x, cell.y+neighbor.y).V
		if other == '.' {
			continue
		}

		openOut := ports[v]&neighbor.out != 0
		openBack := ports[other]&neighbor.back != 0
		if openOut != openBack {
			return false // If our out and the neighbor's out are not in sync, the candidate don't fit
		}
	}
	return true
}
