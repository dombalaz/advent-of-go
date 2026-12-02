package main

import "github.com/dombalaz/advent-of-go/y2026"

type part func(input string) (string, error)

// solution holds the parts of a day; a nil part is not solved yet.
type solution struct {
	P1, P2 part
}

var solutions = map[int]map[int]solution{
	2026: {
		1: {y2026.Day01P1, y2026.Day01P2},
	},
}
