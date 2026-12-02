package core

import (
	"context"
	"io"

	"github.com/dombalaz/advent-of-go/y2016"
	"github.com/dombalaz/advent-of-go/y2016/day10"
	"github.com/dombalaz/advent-of-go/y2025/day01"
)

type Year int
type Day int

type ProblemSolver interface {
	SolveP1(ctx context.Context, r io.Reader) (string, error)
	SolveP2(ctx context.Context, r io.Reader) (string, error)
}

func NewProblemSolver(year Year, day Day) ProblemSolver {
	switch year {
	case Year16:
		switch day {
		case Day01:
			return &y2016.Solver01{}
		case Day02:
			return &y2016.Solver02{}
		case Day03:
			return &y2016.Solver03{}
		case Day04:
			return &y2016.Solver04{}
		case Day05:
			return &y2016.Solver05{}
		case Day06:
			return &y2016.Solver06{}
		case Day07:
			return &y2016.Solver07{}
		case Day08:
			return &y2016.Solver08{}
		case Day09:
			return &y2016.Solver09{}
		case Day10:
			return &day10.Solver{}
		}
	case Year25:
		return &day01.Solver{}
	}
	return nil
}

const (
	Year15 = 15
	Year16 = 16
	Year25 = 25
	Year26 = 26
)

const (
	Day01 = iota + 1
	Day02
	Day03
	Day04
	Day05
	Day06
	Day07
	Day08
	Day09
	Day10
)
