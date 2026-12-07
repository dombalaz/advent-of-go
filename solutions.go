package main

import (
	"github.com/dombalaz/advent-of-go/y2025"
	"github.com/dombalaz/advent-of-go/y2026"
)

type part func(input string) (string, error)

// solution holds the parts of a day; a nil part is not solved yet.
type solution struct {
	P1, P2 part
}

type puzzle struct {
	Year, Day int
}

var solutions = map[puzzle]solution{
	{25, 1}: {y2025.Day01P1, y2025.Day01P2},
	{26, 1}: {y2026.Day01P1, y2026.Day01P2},
	{26, 2}: {y2026.Day02P1, y2026.Day02P2},
	{26, 3}: {y2026.Day03P1, y2026.Day03P2},
	{26, 4}: {y2026.Day04P1, y2026.Day04P2},
	{26, 5}: {y2026.Day05P1, y2026.Day05P2},
}
