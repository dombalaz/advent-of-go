package y2025_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2025"
	"github.com/stretchr/testify/require"
)

const day01Input = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`

func TestDay01P1(t *testing.T) {
	r, err := y2025.Day01P1(day01Input)
	require.NoError(t, err)
	require.Equal(t, "3", r)
}

func TestDay01P2(t *testing.T) {
	r, err := y2025.Day01P2(day01Input)
	require.NoError(t, err)
	require.Equal(t, "6", r)
}

func TestDay01InvalidInstruction(t *testing.T) {
	_, err := y2025.Day01P1("X10")
	require.Error(t, err)
}
