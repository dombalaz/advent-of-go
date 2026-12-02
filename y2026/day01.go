package y2026

import (
	"strconv"

	"github.com/dombalaz/advent-of-go/y2026/mcmap"
)

func Day01P1(input string) (string, error) {
	return solveD1(input, func(m mcmap.MCMap) (int, bool) { return m.PopMost() })
}

func Day01P2(input string) (string, error) {
	return solveD1(input, func(m mcmap.MCMap) (int, bool) { return m.PopLeast() })
}

func solveD1(input string, f func(mcmap.MCMap) (int, bool)) (string, error) {
	vs, err := parseInts(input)
	if err != nil {
		return "", err
	}

	m := make(mcmap.MCMap)
	for _, v := range vs {
		m.Push(v)
	}

	r := 1
	for range 3 {
		v, _ := f(m)
		r *= v
	}

	return strconv.Itoa(r), nil
}
