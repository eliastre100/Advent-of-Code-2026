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

type TraceId struct {
	Id  int
	Gen int
}

type Cell struct {
	V     rune
	board *Board
	x     int
	y     int

	TraceId TraceId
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

func Any[T any](v []T, check func(T) bool) bool {
	for _, elem := range v {
		if check(elem) {
			return true
		}
	}
	return false
}

func (cell *Cell) FitForward(v rune, forward int, traceId TraceId, from *Cell, remaining int) bool {
	if !cell.Fit(v) {
		return false
	}

	oldValue := cell.V
	cell.V = v
	defer func() { cell.V = oldValue }()
	remaining--

	for _, neighbor := range neighbors {
		if ports[v]&neighbor.out == 0 {
			continue
		}
		next := cell.board.At(cell.x+neighbor.x, cell.y+neighbor.y)
		if next == from {
			continue
		}

		if next.V != '.' {
			if next.TraceId == traceId {
				return remaining == 0
			}
			return true
		}

		if forward == 0 {
			return true
		}
		return Any(next.Options(), func(option rune) bool {
			return next.FitForward(option, forward-1, traceId, cell, remaining)
		})
	}
	return false
}

func (cell *Cell) Bubble(bubble func(c *Cell, from *Cell), traceId TraceId, from *Cell) {
	bubble(cell, from)
	cell.TraceId = traceId

	for _, neighbor := range neighbors {
		open := ports[cell.V]&neighbor.out != 0
		o := cell.board.At(cell.x+neighbor.x, cell.y+neighbor.y)
		if open && o.V != '#' && o.TraceId.Id != traceId.Id {
			o.Bubble(bubble, traceId, cell)
		}
	}
}

/*
for _, neighbor := range neighbors {
		other := cell.board.At(cell.x+neighbor.x, cell.y+neighbor.y)
		if other.V == '.' {
			continue
			// Check firForward -1
		}

		openOut := ports[v]&neighbor.out != 0
		openBack := ports[other.V]&neighbor.back != 0
		if openOut != openBack {
			return false // If our out and the neighbor's out are not in sync, the candidate don't fit
		}
		if forward == 0 && other.TraceId == traceId {
			return false
		}
		if other.V == '#' || (forward > 0 && !Any(other.Options(), func(option rune) bool {
			return other.FitForward(option, forward-1, traceId)
		})) {
			return false
		}

	}

	return true
*/

// 8600559799 low
// 8616953415 low
