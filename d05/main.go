package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

func Map[T, U any](slice []T, f func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = f(v)
	}
	return result
}

func mustInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func parseBtn(s string) Btn {
	label := s[1 : len(s)-1]
	from, to, hasArrow := strings.Cut(label, "->")

	switch {
	case label == "oct":
		return OctalBtn()
	case label == "bksp":
		return RemoveBtn()
	case label[0] == '*':
		return MultiplyBtn(mustInt(label[1:]))
	case label[0] == '/':
		return DivideBtn(mustInt(label[1:]))
	case hasArrow:
		return ReplaceBtn(mustInt(from), mustInt(to))
	default:
		return DigitBtn(mustInt(label))
	}
}

func searchCombination(microwave Microwave, btns []Btn, results map[int]interface{}, depth int, limitDepth bool) {
	if limitDepth && depth >= 3 {
		return
	}

	for _, btn := range btns {
		m := microwave
		if err := btn(&m); err != nil {
			panic(err)
		}
		if m.Value > 9999 {
			continue
		}
		if _, ok := results[m.Value]; ok && !limitDepth {
			continue
		} else {
			results[m.Value] = true
			searchCombination(m, btns, results, depth+1, limitDepth)
		}
	}
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "\n", "", -1))

	btns := Map(strings.Fields(string(data)), parseBtn)

	// Part 1
	results := make(map[int]interface{})
	searchCombination(Microwave{}, btns, results, 0, true)

	res := 0
	for k, _ := range results {
		res += k
	}
	println(res)

	results = make(map[int]interface{})
	searchCombination(Microwave{}, btns, results, 0, false)

	res = 0
	for k, _ := range results {
		res += k
	}
	println(res)
}
