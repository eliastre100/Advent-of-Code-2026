package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

type Instruction int

const (
	Unknown Instruction = iota
	Red
	Orange
	Yellow
	Green
	Blue
	Violet
)

var instructionMapping = map[byte]Instruction{
	'r': Red,
	'o': Orange,
	'y': Yellow,
	'g': Green,
	'b': Blue,
	'v': Violet,
	'?': Unknown,
}

type Barcode struct {
	Sequence []Instruction
}

func NewBarcode(src string) *Barcode {
	seq := make([]Instruction, len(src))
	for i, c := range src {
		seq[i] = instructionMapping[byte(c)]
	}
	return &Barcode{Sequence: seq}
}

func (b *Barcode) PrintSequence() []Instruction {
	for i := 1; i < len(b.Sequence); i++ {
		seq, err := b.Match(slices.Clone(b.Sequence[:i]))
		if err == nil {
			return seq
		}
	}
	return slices.Clone(b.Sequence)
}

func (b *Barcode) Match(seq []Instruction) ([]Instruction, error) {
	seqLen := len(seq)

	for i, instr := range b.Sequence {
		ev := &seq[i%seqLen]
		if *ev != instr {
			if instr != Unknown {
				if *ev == Unknown {
					*ev = instr
				} else {
					return nil, fmt.Errorf("impossible match")
				}
			}
		}
	}
	return seq, nil
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		barcode := NewBarcode(line)
		seq := barcode.PrintSequence()
		count += len(seq)
	}
	println(count)

	giant := NewBarcode(strings.Replace(string(data), "\n", "", -1))
	seq := giant.PrintSequence()
	println(len(seq))
}
