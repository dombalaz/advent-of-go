package y2026

import (
	"fmt"
	"strconv"
	"strings"
)

func parseInts(input string) ([]int, error) {
	var vs []int
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		v, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("parse %q: %w", line, err)
		}
		vs = append(vs, v)
	}
	return vs, nil
}
