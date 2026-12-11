package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
)

type Operation func(int64) int64

type Option interface {
	Apply(acc Acc, op Operation) []Acc
}

type LessThan struct {
	V int64
}

func (o LessThan) Apply(acc Acc, op Operation) []Acc {
	minp, maxp := op(acc.Min), op(acc.Max)
	lo, hi := min(minp, maxp), max(minp, maxp)

	return []Acc{
		{Min: lo, Max: min(hi, o.V-1), V: op(acc.V)},     // matching
		{Min: max(acc.Min, o.V), Max: acc.Max, V: acc.V}, // not matching
	}
}

type MoreThan struct {
	V int64
}

func (o MoreThan) Apply(acc Acc, op Operation) []Acc {
	minp, maxp := op(acc.Min), op(acc.Max)
	lo, hi := min(minp, maxp), max(minp, maxp)

	return []Acc{
		{Min: max(lo, o.V+1), Max: hi, V: op(acc.V)},
		{Min: acc.Min, Max: min(acc.Max, o.V), V: acc.V},
	}
}

type Acc struct {
	Min int64
	Max int64
	V   int64
}

func (a Acc) Apply(op Operation, options ...Option) []Acc {
	if len(options) == 0 {
		minp, maxp := op(a.Min), op(a.Max)

		return []Acc{
			{Min: min(minp, maxp), Max: max(minp, maxp), V: op(a.V)},
		}
	}

	var res []Acc
	for _, o := range options {
		res = append(res, o.Apply(a, op)...)
	}
	res = slices.DeleteFunc(res, func(acc Acc) bool {
		return !acc.isPossible()
	})
	return res
}

func Merge(ranges []Acc) []Acc {
	if len(ranges) == 0 {
		return ranges
	}

	slices.SortFunc(ranges, func(a, b Acc) int {
		return int(a.Min - b.Min)
	})
	var res []Acc
	curr := ranges[0]
	for _, acc := range ranges[1:] {
		if acc.Min <= curr.Max+1 {
			curr.Max = max(curr.Max, acc.Max)
		} else {
			res = append(res, curr)
			curr = acc
		}
	}
	res = append(res, curr)
	return res
}

func (a Acc) Add(x int64, options ...Option) []Acc {
	op := func(v int64) int64 {
		return v + x
	}

	return a.Apply(op, options...)
}

func (a Acc) Sub(x int64, options ...Option) []Acc {
	op := func(v int64) int64 {
		return x - v
	}

	return a.Apply(op, options...)
}

func (a Acc) isPossible() bool {
	return a.Min <= a.Max
}

const MaxInt = int64(^uint64(0) >> 1)

var parser = regexp.MustCompile(`acc = (acc|-?\d+) ([+\-]) (acc|-?\d+)(?: if acc ([<>]) (-?\d+))?`)

func NewInstruction(def string) func(acc []Acc) []Acc {
	groups := parser.FindStringSubmatch(def)
	var options []Option
	var f func(acc Acc) []Acc

	if groups[4] != "" {
		v, err := strconv.ParseInt(groups[5], 10, 64)
		if err != nil {
			panic(err)
		}

		switch groups[4] {
		case "<":
			options = append(options, LessThan{V: v})
		case ">":
			options = append(options, MoreThan{V: v})
		}
	}

	switch groups[2] {
	case "+":
		f = func(acc Acc) []Acc {
			v, err := strconv.ParseInt(groups[3], 10, 64)
			if err != nil {
				panic(err)
			}
			return acc.Add(-v, options...)
		}
	case "-":
		f = func(acc Acc) []Acc {
			v, err := strconv.ParseInt(groups[1], 10, 64)
			if err != nil {
				panic(err)
			}
			return acc.Sub(v, options...)
		}
	}

	return func(accs []Acc) []Acc {
		var res []Acc
		for _, acc := range accs {
			res = append(res, f(acc)...)
		}
		return res
	}
}

func main() {
	data, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}

	acc := []Acc{{Min: 2026, Max: 2026, V: 2026}}
	scanner := bufio.NewScanner(data)
	var instructions []func(acc []Acc) []Acc
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		instructions = append(instructions, NewInstruction(line))
	}
	slices.Reverse(instructions)
	for d, i := range instructions {
		fmt.Printf("%d/%d\n", d+1, len(instructions))
		acc = Merge(i(acc))
	}

	total := int64(0)
	for _, i := range acc {
		total += i.Max - i.Min + 1
	}

	fmt.Printf("%+v\n", total)
}
