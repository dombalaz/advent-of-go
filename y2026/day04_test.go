package y2026_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2026"
	"github.com/stretchr/testify/require"
)

func TestDay04P1(t *testing.T) {
	tcs := []struct {
		input    string
		expected string
	}{
		{
			input:    "rgbrgbrgbr",
			expected: "3",
		},
		{
			input:    "?rv",
			expected: "2",
		},
		{
			input:    "o??v???y",
			expected: "5",
		},
		{
			input:    "??bg?v??",
			expected: "4",
		},
		{
			input:    "??b?????",
			expected: "1",
		},
		{
			input:    "???",
			expected: "1",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.input, func(t *testing.T) {
			actual, err := y2026.Day04P1(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.expected, actual)
		})
	}
}

const barcode = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`

func TestDay04P2(t *testing.T) {
	actual, err := y2026.Day04P2(barcode)
	require.NoError(t, err)
	require.Equal(t, "16", actual)
}
