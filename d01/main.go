package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type candidate struct {
	id          int
	occurrences int
}

func main() {
	dataPath := os.Args[1]
	data, err := os.ReadFile(dataPath)
	if err != nil {
		panic(err)
	}

	things := make(map[int]int)
	for _, l := range strings.Split(string(data), "\n") {
		if len(l) == 0 {
			continue
		}
		id, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}
		things[id] += 1
	}
	top := make([]candidate, 0, len(things))
	for id, v := range things {
		top = append(top, candidate{id, v})
	}
	slices.SortFunc(top, func(a, b candidate) int {
		return b.occurrences - a.occurrences
	})

	fmt.Printf("%+v\n", top[:3])
	res := 1
	for _, a := range top[:3] {
		res *= a.id
	}
	fmt.Printf("%+v\n", res)

	fmt.Printf("%+v\n", top[len(top)-3:])
	res = 1
	for _, a := range top[len(top)-3:] {
		res *= a.id
	}
	fmt.Printf("%+v\n", res)
}
