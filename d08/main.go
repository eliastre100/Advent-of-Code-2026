package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parse(data string) (string, int, int) {
	lines := strings.Split(data, "\n")
	seedParts := strings.Split(lines[0], ": ")
	startParts := strings.Split(lines[1], ": ")
	passLenParts := strings.Split(lines[2], ": ")
	passLen, _ := strconv.Atoi(passLenParts[1])
	start, _ := strconv.Atoi(startParts[1])
	return seedParts[1], start, passLen
}

func stepSizes(seedSize int, passwordEnd int) []int {
	index := make([]int, 0)
	size := seedSize
	for i := 0; size < passwordEnd; i++ {
		size += i
		index = append(index, size)
	}
	return index
}

type Password struct {
	Seed      string
	Steps     int
	V         []int
	stepSizes []int
}

func NewPassword(seed string, start int, length int) *Password {
	p := &Password{Seed: seed, Steps: 0, V: make([]int, 0, length)}
	for i := 0; i < length; i++ {
		p.V = append(p.V, start+i)
	}
	p.stepSizes = stepSizes(len(seed), start+length)
	for l := len(seed); l < start-1+length; {
		p.Steps++
		l += p.Steps
	}
	return p
}

func (p *Password) isSolved() bool {
	seedSize := len(p.Seed)
	for _, n := range p.V {
		if n-1 >= seedSize {
			return false
		}
	}
	return true
}

func (p *Password) Solve() {
	if p.isSolved() {
		return
	}
	endStep := p.stepSizes[p.Steps] // stepSize is a size not an index
	startStep := endStep - p.Steps
	for i, v := range p.V {
		if startStep < v {
			p.V[i] = endStep - v + p.Steps
		}
	}
	p.Steps -= 1
	p.Solve()
}

func (p *Password) String() string {
	str := make([]rune, 0)
	seed := []rune(p.Seed)
	for _, v := range p.V {
		str = append(str, seed[v-1])
	}
	return string(str)
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	seed, start, passLen := parse(string(data))
	p1 := NewPassword(seed, start, passLen)
	p2 := NewPassword(seed, start+100000000000000, passLen)

	p1.Solve()
	p2.Solve()
	fmt.Printf("password1: %s\n", p1)
	fmt.Printf("password2: %s\n", p2)
}
