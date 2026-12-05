package main

type Btn func(*Microwave) error

func DigitBtn(v int) Btn {
	return func(m *Microwave) error {
		return m.Append(v)
	}
}

func MultiplyBtn(v int) Btn {
	return func(m *Microwave) error {
		return m.Multiply(v)
	}
}

func DivideBtn(v int) Btn {
	return func(m *Microwave) error {
		return m.Divide(v)
	}
}

func ReplaceBtn(from int, to int) Btn {
	return func(m *Microwave) error {
		return m.Replace(from, to)
	}
}

func OctalBtn() Btn {
	return func(m *Microwave) error {
		return m.Octal()
	}
}

func RemoveBtn() Btn {
	return func(m *Microwave) error {
		return m.Remove()
	}
}
