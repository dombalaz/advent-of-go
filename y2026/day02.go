package y2026

import (
	"strconv"
	"strings"
)

func Day02P1(input string) (string, error) {
	waypoints := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	var current, steps int

	for _, v := range input {
		next := waypoints[v]

		steps += next - current
		if next <= current {
			steps += 6
		}
		current = next

	}

	return strconv.FormatInt(int64(steps), 10), nil
}

func Day02P2(input string) (string, error) {
	return Day02P1(orderProgram(input))
}

func orderProgram(input string) string {
	var res strings.Builder

	for _, c := range "rvbgyo" {
		count := strings.Count(input, string(c))
		res.WriteString(strings.Repeat(string(c), count))
	}

	return res.String()
}
