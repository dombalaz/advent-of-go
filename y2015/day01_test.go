package y2015_test

import (
	"strings"
	"testing"

	"github.com/dombalaz/advent-of-go/y2015"
	"github.com/stretchr/testify/require"
)

func TestSolveD01_Part1(t *testing.T) {
	tcs := []struct {
		in string
		w  int
	}{
		{
			in: "(())",
			w:  0,
		},
		{
			in: "()()",
			w:  0,
		},
		{
			in: "(((",
			w:  3,
		},
		{
			in: "(()(()(",
			w:  3,
		},
		{
			in: "))(((((",
			w:  3,
		},
		{
			in: "())",
			w:  -1,
		},
		{
			in: "))(",
			w:  -1,
		},
		{
			in: ")))",
			w:  -3,
		},
		{
			in: ")())())",
			w:  -3,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.in, func(t *testing.T) {
			r, _ := y2015.SolveD01(strings.NewReader(tc.in))
			if tc.w != r {
				require.Equal(t, tc.w, r)
			}
		})
	}
}

func TestSolveD01_Part2(t *testing.T) {
	tcs := []struct {
		in string
		w  int
	}{
		{
			in: ")",
			w:  1,
		},
		{
			in: "()())",
			w:  5,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.in, func(t *testing.T) {
			_, r := y2015.SolveD01(strings.NewReader(tc.in))
			if tc.w != r {
				require.Equal(t, tc.w, r)
			}
		})
	}
}
