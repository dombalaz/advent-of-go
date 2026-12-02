package mcmap_test

import (
	"testing"

	"github.com/dombalaz/advent-of-go/y2026/mcmap"
	"github.com/stretchr/testify/require"
)

func TestMCMap_Push(t *testing.T) {
	tcs := []struct {
		name     string
		expected mcmap.MCMap
		do       func(m mcmap.MCMap)
	}{
		{
			name:     "simple push",
			expected: map[int]int{1: 1},
			do:       func(m mcmap.MCMap) { m.Push(1) },
		},
		{
			name:     "single id push",
			expected: map[int]int{1: 2},
			do: func(m mcmap.MCMap) {
				m.Push(1)
				m.Push(1)
			},
		},
		{
			name:     "multiple ids push",
			expected: map[int]int{1: 1, 2: 1},
			do: func(m mcmap.MCMap) {
				m.Push(1)
				m.Push(2)
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			m := make(mcmap.MCMap)
			tc.do(m)
			require.Equal(t, tc.expected, m)
		})
	}
}

func TestMCMap_PopLeast(t *testing.T) {
	tcs := []struct {
		name     string
		m        mcmap.MCMap
		expected int
		empty    bool
	}{
		{
			name:     "empty pop",
			m:        map[int]int{},
			expected: 0,
			empty:    true,
		},
		{
			name:     "single id pop",
			m:        map[int]int{1: 1},
			expected: 1,
		},
		{
			name:     "multiple ids pop",
			m:        map[int]int{1: 1, 2: 2},
			expected: 1,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			actual, ok := tc.m.PopLeast()
			require.Equal(t, tc.expected, actual)
			require.Equal(t, !tc.empty, ok)
		})
	}
}

func TestMCMap_PopMost(t *testing.T) {
	tcs := []struct {
		name     string
		m        mcmap.MCMap
		expected int
		empty    bool
	}{
		{
			name:     "empty pop",
			m:        map[int]int{},
			expected: 0,
			empty:    true,
		},
		{
			name:     "single id pop",
			m:        map[int]int{1: 1},
			expected: 1,
		},
		{
			name:     "multiple ids pop",
			m:        map[int]int{1: 1, 2: 2},
			expected: 2,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			actual, ok := tc.m.PopMost()
			require.Equal(t, tc.expected, actual)
			require.Equal(t, !tc.empty, ok)
		})
	}
}
