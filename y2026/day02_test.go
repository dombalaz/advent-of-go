package y2026_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2026"
	"github.com/stretchr/testify/require"
)

func TestDay02P1(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "obbvb", want: "16"},
		{input: "roygbv", want: "11"},
		{input: "vbgyor", want: "30"},
		{input: "vvvvvv", want: "35"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			actual, err := y2026.Day02P1(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, actual)
		})
	}
}

func TestDay02P2(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "rybryb", want: "32"},
		{input: "vrvbvg", want: "33"},
		{input: "groovyyoyo", want: "55"},
		{input: "roygbvroygbvroygbv", want: "103"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			actual, err := y2026.Day02P2(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, actual)
		})
	}
}
