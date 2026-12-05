package main

import (
	"errors"
	"math"
	"strconv"
)

type Microwave struct {
	Value int
}

func (m *Microwave) Append(v int) error {
	m.Value = m.Value*10 + v
	return nil
}

func (m *Microwave) Multiply(v int) error {
	m.Value *= v
	return nil
}

func (m *Microwave) Divide(v int) error {
	if v == 0 {
		return errors.New("divide by zero")
	}
	m.Value /= v
	return nil
}

func (m *Microwave) Replace(from int, to int) error {
	if m.Value == 0 && from == 0 {
		m.Value = to
		return nil
	}

	rem := m.Value
	m.Value = 0
	for i := 0; rem > 0; i++ {
		digit := rem % 10
		rem = rem / 10
		if digit == from {
			digit = to
		}
		m.Value = m.Value + (digit * int(math.Pow10(i)))
	}
	return nil
}

func (m *Microwave) Octal() error {
	rem := strconv.FormatInt(int64(m.Value), 8)
	m.Value = 0
	for _, digit := range rem {
		v, err := strconv.Atoi(string(digit))
		if err != nil {
			return err
		}
		if err = m.Append(v); err != nil {
			return err
		}
	}
	return nil
}

func (m *Microwave) Remove() error {
	return m.Divide(10)
}
