package main

import (
	"fmt"
	"slices"
	"strings"
)

type Candidate struct {
	Distance  int
	Positions []Position
}

func (c Candidate) Key() string {
	var parts []string
	for _, pos := range c.Positions {
		parts = append(parts, fmt.Sprintf("(%d,%d)", pos.x, pos.y))
	}
	slices.Sort(parts)
	return strings.Join(parts, "")
}

func (c Candidate) isSafe(m *Map) bool {
	for _, pos := range c.Positions {
		if !slices.Contains(m.Harbors, pos) {
			return false
		}
	}
	return true
}
