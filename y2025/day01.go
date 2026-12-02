package y2025

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dombalaz/advent-of-go/y2025/dial"
)

const dialStart = 50

func Day01P1(input string) (string, error) {
	d, err := runDial(input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(d.StopZeroCounter()), nil
}

func Day01P2(input string) (string, error) {
	d, err := runDial(input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(d.StepZeroCounter()), nil
}

func runDial(input string) (dial.Dial, error) {
	d := dial.New(dialStart)

	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 2 {
			return d, fmt.Errorf("invalid instruction: %q", line)
		}

		n, err := strconv.Atoi(line[1:])
		if err != nil {
			return d, fmt.Errorf("parse %q: %w", line, err)
		}

		switch line[0] {
		case 'R':
			d.Up(n)
		case 'L':
			d.Down(n)
		default:
			return d, fmt.Errorf("unexpected instruction: %q", line)
		}
	}

	return d, nil
}
