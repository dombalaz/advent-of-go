package y2026

import (
	"strconv"
	"strings"
)

/*
My previous solution was horendous. I was basically doing all permutation on ?
and trying to find smallest possible number from all inputs. The solution was
working. P1 was fine but it was immediately clear that P2 couldn't be solved in
that way. The number of combinations to check would be somewhere around 2^10k.

This solution is much more simple it also took much less time to actualy write
and understand.
*/
func Day04P1(input string) (string, error) {
	strs := strings.Split(input, "\n")
	var r int

	for _, v := range strs {
		r += shortestSequence(v)
	}

	return strconv.Itoa(r), nil
}

func Day04P2(input string) (string, error) {
	barcode := strings.ReplaceAll(input, "\n", "")
	return strconv.Itoa(shortestSequence(barcode)), nil
}

func splitByN(s string, n int) []string {
	var r []string
	for i := 0; i < len(s); i += n {
		end := i + n
		if end < len(s) {
			r = append(r, s[i:i+n])
		} else {
			r = append(r, s[i:])
		}
	}
	return r
}

func shortestSequence(s string) int {
	for i := 1; i < len(s); i++ {
		subs := splitByN(s, i)
		if equalAllSubs(subs) {
			return i
		}
	}

	return len(s)
}

func equalAllSubs(subs []string) bool {
	for i, sub := range subs[:len(subs)-1] {
		for _, toCompare := range subs[i:] {
			if !equalSubs(sub, toCompare) {
				return false
			}
		}
	}
	return true
}

func equalSubs(l, r string) bool {
	if len(l) < len(r) {
		return false
	}
	for i := 0; i < len(r); i++ {
		lc, rc := l[i], r[i]
		if lc != '?' && rc != '?' {
			if lc != rc {
				return false
			}
		}
	}
	return true
}
