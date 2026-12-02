package y2026_test

import (
	_ "embed"
	"testing"

	"github.com/dombalaz/advent-of-go/y2026"
	"github.com/stretchr/testify/require"
)

//go:embed testfiles/day01.txt
var d1Input string

func TestDay01P1(t *testing.T) {
	r, err := y2026.Day01P1(d1Input)
	require.NoError(t, err)
	require.Equal(t, "186276", r)
}

func TestDay01P2(t *testing.T) {
	r, err := y2026.Day01P2(d1Input)
	require.NoError(t, err)
	require.Equal(t, "193050", r)
}
