package main

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Position struct {
	X int
	Y int
}

type Equation struct {
	Coeff map[string]int
	Pos   Position
}

func (e Equation) Position() (Position, error) {
	if !e.isSolved() {
		return Position{}, errors.New(fmt.Sprint("not solved yet"))
	}
	coeffKeys := slices.Collect(maps.Keys(e.Coeff))
	return Position{
		X: e.Pos.X / e.Coeff[coeffKeys[0]],
		Y: e.Pos.Y / e.Coeff[coeffKeys[0]],
	}, nil
}

func (e Equation) isSolved() bool {
	return len(e.Coeff) == 1
}

func (e Equation) Scale(i int) Equation {
	eq := Equation{
		Coeff: make(map[string]int),
		Pos: Position{
			X: e.Pos.X * i,
			Y: e.Pos.Y * i,
		},
	}
	for term, count := range e.Coeff {
		eq.Coeff[term] = count * i
	}
	return eq
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func (e Equation) Simplify(o Equation, by string) Equation {
	eCount, oCount := e.Coeff[by], o.Coeff[by]
	if eCount == 0 || oCount == 0 {
		return e
	}
	g := gcd(int(math.Abs(float64(eCount))), int(math.Abs(float64(oCount))))
	e = e.Scale(oCount / g)
	o = o.Scale(-(eCount / g))
	n := Equation{
		Coeff: make(map[string]int),
		Pos: Position{
			X: e.Pos.X + o.Pos.X,
			Y: e.Pos.Y + o.Pos.Y,
		},
	}

	for _, eq := range []Equation{e, o} {
		for term, count := range eq.Coeff {
			n.Coeff[term] += count
			if n.Coeff[term] == 0 {
				delete(n.Coeff, term)
			}
		}
	}
	return n
}

var (
	exactPositionRegex, _    = regexp.Compile("(\\w+) is at (\\d+),(\\d+)")
	distancePositionRegex, _ = regexp.Compile("(\\w+) is ([-+]-?\\d+),([-+]?\\d+) from (\\w+)")
	betweenPositionRegex, _  = regexp.Compile("(\\w+) is between (\\w+) and (\\w+)")
)

func toI(str string) int {
	v, err := strconv.Atoi(str)
	if err != nil {
		panic(err)
	}
	return v
}

func Map[T, U any](slice []T, f func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = f(v)
	}
	return result
}

func Solve(equations []Equation, needle string) (Position, error) {
	eqMap := make(map[string][]*Equation)
	for _, equation := range equations {
		for term, _ := range equation.Coeff {
			eqMap[term] = append(eqMap[term], &equation)
		}
	}

	for _, eq := range eqMap[needle] {
		if eq.isSolved() {
			return eq.Position()
		}
	}

	target := eqMap[needle][0]
	simplifierTerm := ""
	var simplifier *Equation
	for term, _ := range target.Coeff {
		if term != needle {
			for _, eq := range eqMap[term] {
				if eq != target {
					simplifier = eq
					break
				}
			}
			simplifierTerm = term
			break
		}
	}

	if simplifier == nil {
		return Position{}, errors.New("No simplifier found")
	}

	return Solve(Map(equations, func(eq Equation) Equation {
		return eq.Simplify(*simplifier, simplifierTerm)
	}), needle)
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	var equations []Equation
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		if m := exactPositionRegex.FindStringSubmatch(line); m != nil {
			equations = append(equations, Equation{
				Coeff: map[string]int{
					m[1]: 1,
				},
				Pos: Position{
					X: toI(m[2]),
					Y: toI(m[3]),
				},
			})
		} else if m := distancePositionRegex.FindStringSubmatch(line); m != nil {
			equations = append(equations, Equation{
				Coeff: map[string]int{
					m[1]: 1,
					m[4]: -1,
				},
				Pos: Position{
					X: toI(m[2]),
					Y: toI(m[3]),
				},
			})
		} else if m := betweenPositionRegex.FindStringSubmatch(line); m != nil {
			equations = append(equations, Equation{
				Coeff: map[string]int{
					m[1]: 2,
					m[2]: -1,
					m[3]: -1,
				},
				Pos: Position{
					X: 0,
					Y: 0,
				},
			})
		} else {
			panic(fmt.Sprintf("unexpected line: %s", line))
		}
	}

	shovel, err := Solve(equations, "SHOVEL")
	if err != nil {
		panic(err)
	}
	x, err := Solve(equations, "X")
	if err != nil {
		panic(err)
	}
	fmt.Printf("SHOVEL: %d,%d\n", shovel.X, shovel.Y)
	fmt.Printf("X: %d,%d\n", x.X, x.Y)
}
