package y2026

import (
	"strconv"
	"strings"

	"github.com/dombalaz/advent-of-go/grid"
)

func Day03P1(input string) (string, error) {
	g := gridFromInput(input)
	return strconv.FormatInt(int64(countSquares(g, false)), 10), nil
}

/*
Geometry hurts my brain more than it should. Here listed formulas should work.

So algo works like this:
* iterate over all -> this selects A
  - iterate over all indices that are in +quadrant (basically Bx > Ax and By > Ay), this gets you m, n
  - compute C, D
  - make sure C and D are not Out of Bounds
  - Check # presence
*/
func Day03P2(input string) (string, error) {
	g := gridFromInput(input)
	return strconv.FormatInt(int64(countSquares(g, true)), 10), nil
}

func gridFromInput(input string) grid.Grid[bool] {
	strs := strings.Split(input, "\n")
	g := grid.New[bool](len(strs[0]), len(strs))
	for i, str := range strs {
		for j := range str {
			if str[j] == '#' {
				g.Set(j, i, true) // This was hidden bug, probably should better use indexes.
			}
		}
	}
	return g
}

func countSquares(g grid.Grid[bool], rotate bool) int {
	var res int
	for i := range g.X() {
		for j := range g.Y() {
			res += countSquaresAtIndex(g, i, j)
			if rotate {
				res += countRotatedSquaresAtIndex(g, i, j)
			}
		}
	}
	return res
}

func countSquaresAtIndex(g grid.Grid[bool], i, j int) int {
	if !g.At(i, j) {
		return 0
	}

	var r int
	x := 1
	y := 1

	for i+x < g.X() && j+y < g.Y() {
		if g.At(i+x, j) && g.At(i, j+y) && g.At(i+x, j+y) {
			r++
		}
		x++
		y++
	}

	return r
}

/*
Ax Ay
Bx By = (Ax + m) (Ay + n)
Cx Cy = (Ax -  n) (Ay + m)
Dx Dy = (Bx - n) (By + m)

Ax Ay = [4, 1]
Bx By = [7, 3] = [4+3, 1+2]
Cx Cy = [2, 4] = [4-2, 1+3]
Dx Cy = [5, 6] = [7-2, 3+3]
m = 3 = Bx - Ax
n = 2 = By - Ay
*/
func countRotatedSquaresAtIndex(g grid.Grid[bool], ax, ay int) int {
	if !g.At(ax, ay) {
		return 0
	}

	var r int
	bx := ax + 1

	for bx < g.X() {
		by := ay + 1
		for by < g.Y() {
			m := bx - ax
			n := by - ay
			cx := ax - n
			cy := ay + m
			dx := bx - n
			dy := by + m

			if cx < 0 || cy >= g.Y() || dx < 0 || dy >= g.Y() {
				by++
				continue
			}

			if g.At(bx, by) && g.At(cx, cy) && g.At(dx, dy) {
				r++
			}

			by++
		}
		bx++
	}

	return r
}
