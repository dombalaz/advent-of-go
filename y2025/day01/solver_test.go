package day01_test

import (
	"context"
	"strings"
	"testing"

	"github.com/dombalaz/advent-of-go/y2025/day01"
	"github.com/stretchr/testify/require"
)

var input string = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`

func TestSolver_SolveP1(t *testing.T) {
	var solver day01.Solver
	w := "3"

	r, err := solver.SolveP1(context.Background(), strings.NewReader(input))

	require.NoError(t, err)
	require.Equal(t, w, r)
}

func TestSolver_SolveP2(t *testing.T) {
	var solver day01.Solver
	w := "6"

	r, err := solver.SolveP2(context.Background(), strings.NewReader(input))

	require.NoError(t, err)
	require.Equal(t, w, r)
}
