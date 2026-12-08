package main

import (
	"fmt"
	"os"
	"slices"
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

func reverse(s string) string {
	tmp := []rune(s)
	slices.Reverse(tmp)
	return string(tmp)
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	seed, start, passLen := parse(string(data))
	str := seed
	for i := 1; len(str) < start+passLen; i++ {
		str = str + reverse(str[i-1:i-1+i])

	}
	fmt.Printf("password: %s\n", str[start-1:start-1+passLen])
}
