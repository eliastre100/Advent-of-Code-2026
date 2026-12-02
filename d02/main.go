package main

import (
	"fmt"
	"os"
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
	fmt.Printf("go from %s to %s -> %d\n", r.waypoint, waypoint, dist)
	r.distance += dist
	r.waypoint = waypoint
}

func main() {
	inst, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	r := Robot{waypoint: Red}
	for _, i := range inst {
		if i == '\n' {
			continue
		}
		r.GoTo(waypoints[i])
	}
	fmt.Printf("%d\n", r.distance)
}
