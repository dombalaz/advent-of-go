package fancymwave_test

import (
	"strconv"
	"testing"

	"github.com/dombalaz/advent-of-go/y2026/fancymwave"
	"github.com/stretchr/testify/require"
)

func TestAppend(t *testing.T) {
	tcs := []struct {
		v        int
		append   int
		expected int
	}{
		{
			v:        0,
			append:   0,
			expected: 0,
		},
		{
			v:        0,
			append:   1,
			expected: 1,
		},
		{
			v:        2,
			append:   3,
			expected: 23,
		},
		{
			v:        34,
			append:   5,
			expected: 345,
		},
		{
			v:        456,
			append:   789,
			expected: 456,
		},
	}

	for _, tc := range tcs {
		t.Run(strconv.Itoa(tc.v)+" ["+strconv.Itoa(tc.append)+"]", func(t *testing.T) {
			f := fancymwave.Append(tc.append)
			actual := f(tc.v)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestTimes(t *testing.T) {
	tcs := []struct {
		v        int
		n        int
		expected int
	}{
		{
			v:        0,
			n:        0,
			expected: 0,
		},
		{
			v:        123,
			n:        11,
			expected: 1353,
		},
		{
			v:        8192,
			n:        2,
			expected: 8192,
		},
	}

	for _, tc := range tcs {
		t.Run(strconv.Itoa(tc.v)+" [*"+strconv.Itoa(tc.n)+"]", func(t *testing.T) {
			f := fancymwave.Times(tc.n)
			actual := f(tc.v)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestDivide(t *testing.T) {
	tcs := []struct {
		v        int
		n        int
		expected int
	}{
		{
			v:        118,
			n:        7,
			expected: 16,
		},
		{
			v:        16,
			n:        7,
			expected: 2,
		},
	}

	for _, tc := range tcs {
		t.Run(strconv.Itoa(tc.v)+" [/"+strconv.Itoa(tc.n)+"]", func(t *testing.T) {
			f := fancymwave.Divide(tc.n)
			actual := f(tc.v)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestReplace(t *testing.T) {
	tcs := []struct {
		v        int
		a        int
		b        int
		expected int
	}{
		{
			v:        101,
			a:        1,
			b:        8,
			expected: 808,
		},
		{
			v:        0,
			a:        0,
			b:        8,
			expected: 8,
		},
	}

	for _, tc := range tcs {
		t.Run(strconv.Itoa(tc.v)+" ["+strconv.Itoa(tc.a)+"->"+strconv.Itoa(tc.b)+"]", func(t *testing.T) {
			f := fancymwave.Replace(tc.a, tc.b)
			actual := f(tc.v)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestOct(t *testing.T) {
	tcs := []struct {
		v        int
		expected int
	}{
		{
			v:        0,
			expected: 0,
		},
		{
			v:        123,
			expected: 173,
		},
		{
			v:        173,
			expected: 255,
		},
	}

	for _, tc := range tcs {
		t.Run(strconv.Itoa(tc.v)+" [oct]", func(t *testing.T) {
			actual := fancymwave.Oct(tc.v)
			require.Equal(t, tc.expected, actual)
		})
	}
}

func TestBksp(t *testing.T) {
	tcs := []struct {
		v        int
		expected int
	}{
		{
			v:        26,
			expected: 2,
		},
		{
			v:        2,
			expected: 0,
		},
		{
			v:        0,
			expected: 0,
		},
	}

	for _, tc := range tcs {
		t.Run(strconv.Itoa(tc.v)+" [bksp]", func(t *testing.T) {
			actual := fancymwave.Bksp(tc.v)
			require.Equal(t, tc.expected, actual)
		})
	}
}
