package y2015

import (
	"io"
)

func SolveD01(r io.Reader) (int, int) {
	bs, err := io.ReadAll(r)
	if err != nil {
		panic("reading input")
	}

	var c int
	var p int

	for i, v := range bs {
		if v == '(' {
			c += 1
		} else {
			c -= 1
		}
		if c < 0 && p == 0 {
			p = i + 1
		}
	}

	return c, p
}
