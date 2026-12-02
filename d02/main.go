package main

import (
	"fmt"
	"os"
	"slices"
)

type Waypoint int

const (
	Red Waypoint = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

var waypoints = map[byte]Waypoint{
	'r': Red,
	'o': Orange,
	'y': Yellow,
	'g': Green,
	'b': Blue,
	'v': Violet,
}

var distances = map[Waypoint]int{
	Red:    0,
	Orange: 1,
	Yellow: 2,
	Green:  3,
	Blue:   4,
	Violet: 5,
}

type Robot struct {
	waypoint Waypoint
	distance int
}

func (r *Robot) GoTo(waypoint Waypoint) {
	dist := distances[waypoint] - distances[r.waypoint]
	if dist < 0 {
		dist += 6
	}
	if r.waypoint == waypoint {
		dist = 6
	}
	r.distance += dist
	r.waypoint = waypoint
}

func main() {
	inst, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	r := Robot{waypoint: Red}
	var program []Waypoint
	for _, i := range inst {
		if i == '\n' {
			continue
		}
		r.GoTo(waypoints[i])
		program = append(program, waypoints[i])
	}
	fmt.Printf("%d\n", r.distance)

	slices.SortFunc(program, func(a, b Waypoint) int {
		da := distances[a]
		db := distances[b]
		if da == 0 {
			da = 7
		}
		if db == 0 {
			db = 7
		}
		return db - da
	})
	r = Robot{waypoint: Red}
	for _, i := range program {
		r.GoTo(i)
	}
	fmt.Printf("%d\n", r.distance)

}
