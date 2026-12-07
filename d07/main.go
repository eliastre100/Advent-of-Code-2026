package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Localisator func() Position

type Position struct {
	X int
	Y int
}
type Distance struct {
	X    int
	Y    int
	From string
}

type Registry struct {
	localisations map[string]*Localisation
}

func NewRegistry() *Registry {
	return &Registry{
		localisations: make(map[string]*Localisation),
	}
}

func (r *Registry) Register(name string, localisation *Localisation) {
	r.localisations[name] = localisation
}

func (r *Registry) Get(name string) *Localisation {
	return r.localisations[name]
}

type Localisation struct {
	Localisator Localisator
	position    *Position
}

func (l *Localisation) Position() Position {
	if l.position == nil {
		p := l.Localisator()
		l.position = &p
	}
	return *l.position
}

func knownPosition(v Position) Localisator {
	return func() Position {
		return v
	}
}

func distancePosition(registry *Registry, distance Distance) Localisator {
	return func() Position {
		o := registry.Get(distance.From).Position()
		return Position{
			X: o.X + distance.X,
			Y: o.Y + distance.Y,
		}
	}
}

func betweenPosition(registry *Registry, bounds []string) Localisator {
	return func() Position {
		x := 0
		y := 0
		for _, bound := range bounds {
			o := registry.Get(bound).Position()
			x += o.X
			y += o.Y
		}
		return Position{
			X: x / len(bounds),
			Y: y / len(bounds),
		}
	}
}

func toI(str string) int {
	v, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return v
}

func toDistance(xStr string, yStr string, from string) Distance {
	x := toI(xStr[1:])
	if xStr[0] == '-' {
		x = -x
	}
	y := toI(yStr[1:])
	if yStr[0] == '-' {
		y = -y
	}
	return Distance{
		X:    x,
		Y:    y,
		From: from,
	}
}

var (
	exactPositionRegex, _    = regexp.Compile("(\\w+) is at (\\d+),(\\d+)")
	distancePositionRegex, _ = regexp.Compile("(\\w+) is ([-+]-?\\d+),([-+]?\\d+) from (\\w+)")
	betweenPositionRegex, _  = regexp.Compile("(\\w+) is between (\\w+) and (\\w+)")
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	registry := NewRegistry()
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		if m := exactPositionRegex.FindStringSubmatch(line); m != nil {
			registry.Register(m[1], &Localisation{
				Localisator: knownPosition(Position{X: toI(m[2]), Y: toI(m[3])}),
			})
		} else if m := distancePositionRegex.FindStringSubmatch(line); m != nil {
			registry.Register(m[1], &Localisation{
				Localisator: distancePosition(registry, toDistance(m[2], m[3], m[4])),
			})
		} else if m := betweenPositionRegex.FindStringSubmatch(line); m != nil {
			registry.Register(m[1], &Localisation{
				Localisator: betweenPosition(registry, []string{m[2], m[3]})})
		} else {
			panic(fmt.Sprintf("unexpected line: %s", line))
		}
	}

	pos := registry.Get("SHOVEL").Position()
	fmt.Printf("%d,%d\n", pos.X, pos.Y)
}
