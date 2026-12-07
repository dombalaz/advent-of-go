package y2026_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2026"
	"github.com/stretchr/testify/require"
)

func TestDay05P1(t *testing.T) {
	actual, err := y2026.Day05P1("[9] [*9] [/2] [1->9] [oct] [bksp]")
	require.NoError(t, err)
	require.Equal(t, "4268", actual)
}

func TestDay05P2(t *testing.T) {
	actual, err := y2026.Day05P2("[9] [*9] [/2] [1->9] [oct] [bksp]")
	require.NoError(t, err)
	require.Equal(t, "35332647", actual)
}
