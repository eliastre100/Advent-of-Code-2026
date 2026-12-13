package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	board := NewBoard(string(data))
	board.Fill()
	fmt.Printf("%s\n", board)
	fmt.Printf("time to partial print: %d\n", board.TimeToPrint())
	board.Repair()
	fmt.Printf("%s\n", board)
	fmt.Printf("time to print: %d\n", board.TimeToPrint())
}
