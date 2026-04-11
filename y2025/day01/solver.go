package day01

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/dombalaz/advent-of-go/y2025/dial"
)

const dialStart = 50

type Solver struct{}

func scan(r io.Reader, ch chan<- string, split bufio.SplitFunc) error {
	defer close(ch)
	scanner := bufio.NewScanner(r)
	scanner.Split(split)
	for scanner.Scan() {
		ch <- scanner.Text()
	}
	if err := scanner.Err(); err != nil && err != io.EOF {
		return err
	}
	return nil
}

func run(r io.Reader, f func(dial.Dial) int) (string, error) {
	ch := make(chan string)
	var scanErr error
	go func() {
		scanErr = scan(r, ch, bufio.ScanLines)
	}()

	d := dial.New(dialStart)

	for line := range ch {
		n, err := strconv.Atoi(line[1:])
		if err != nil {
			return "", err
		}
		switch line[0] {
		case 'R':
			d.Up(n)
		case 'L':
			d.Down(n)
		default:
			return "", fmt.Errorf("unexpected instruction: %v", line[0])
		}
	}

	if scanErr != nil {
		return "", scanErr
	}

	return strconv.FormatInt(int64(f(d)), 10), nil
}

func (s *Solver) SolveP1(ctx context.Context, r io.Reader) (string, error) {
	f := func(d dial.Dial) int {
		return d.StopZeroCounter()
	}
	return run(r, f)
}

func (s *Solver) SolveP2(ctx context.Context, r io.Reader) (string, error) {
	f := func(d dial.Dial) int {
		return d.StepZeroCounter()
	}
	return run(r, f)
}
