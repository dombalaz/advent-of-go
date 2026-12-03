package y2026_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2026"
	"github.com/stretchr/testify/require"
)

const g1 = `#...#
.....
.....
.....
#...#`

const g2 = `.#..#
.....
.....
.#..#
.....`

const g3 = `.....
.....
.##..
.##..
.....`

const g4 = `#.###
.##.#
##.##
.#.#.
.##.#`

const g5 = `#..#
.##.
.##.
#..#`

const g6 = `#...#
.....
..#.#
.....
#.#.#`

const g7 = `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

const g8 = `.##..
.##.#
.....
#.##.
..##.`

const g9 = `#.#.#
.....
#.#.#
.....
#.#.#`

const g10 = `#####
#####
#####
#####
#####`

const g11 = `.#...
....#
.....
#....
...#.`

const g12 = `..#..
.....
#...#
.....
..#..`

const g13 = `....#..
.......
#......
.......
......#
.......
..#....`

const g14 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

const g15 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

const g16 = `#.###
.##.#
##.##
.#.#.
.##.#`

const g17 = `#######
#######
#######
#######
#######
#######
#######`

func TestDay03P1(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "biggest square",
			input:    g1,
			expected: "1",
		},
		{
			name:     "single field square",
			input:    g2,
			expected: "1",
		},
		{
			name:     "single small field square",
			input:    g3,
			expected: "1",
		},
		{
			name:     "single square filled map",
			input:    g4,
			expected: "1",
		},
		{
			name:     "multiple squares simple 1",
			input:    g5,
			expected: "2",
		},
		{
			name:     "multiple squares simple 2",
			input:    g6,
			expected: "2",
		},
		{
			name:     "multiple squares simple 3",
			input:    g7,
			expected: "2",
		},
		{
			name:     "multiple squares simple 4",
			input:    g8,
			expected: "2",
		},
		{
			name:     "multiple squares complex",
			input:    g9,
			expected: "5",
		},
		{
			name:     "multiple squares full",
			input:    g10,
			expected: "30",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := y2026.Day03P1(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestDay03P2(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "biggest square",
			input:    g1,
			expected: "1",
		},
		{
			name:     "single bordered rotated square 1",
			input:    g11,
			expected: "1",
		},
		{
			name:     "single bordered rotated square 2",
			input:    g12,
			expected: "1",
		},
		{
			name:     "single bordered rotated square 4",
			input:    g13,
			expected: "1",
		},
		{
			name:     "multiple squares not rotated",
			input:    g14,
			expected: "6",
		},
		{
			name:     "multiple squares rotated",
			input:    g15,
			expected: "6",
		},
		{
			name:     "multiple squares combined",
			input:    g16,
			expected: "5",
		},
		{
			name:     "full grid",
			input:    g17,
			expected: "196",
		},
	}
	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := y2026.Day03P2(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, actual)
		})
	}
}
