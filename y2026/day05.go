package y2026

import (
	"strconv"
	"strings"

	"github.com/dombalaz/advent-of-go/y2026/fancymwave"
)

func Day05P1(input string) (string, error) {
	ops, err := parseOps(input)
	if err != nil {
		return "", err
	}

	set := make(map[int]struct{})
	for _, op1 := range ops {
		v1 := op1(0)
		set[v1] = struct{}{}
		for _, op2 := range ops {
			v2 := op2(v1)
			set[v2] = struct{}{}
			for _, op3 := range ops {
				set[op3(v2)] = struct{}{}
			}
		}
	}

	var r int
	for k := range set {
		r += k
	}

	return strconv.Itoa(r), nil
}

func Day05P2(input string) (string, error) {
	ops, err := parseOps(input)
	if err != nil {
		return "", err
	}

	m := make(map[int]struct{})
	runOps(m, ops, 0)

	var r int
	for k := range m {
		r += k
	}

	return strconv.Itoa(r), nil
}

func runOps(m map[int]struct{}, ops []fancymwave.Operation, v int) {
	for _, op := range ops {
		newPossible := op(v)
		if _, ok := m[newPossible]; !ok {
			m[newPossible] = struct{}{}
			runOps(m, ops, newPossible)
		}
	}
}

func parseOps(input string) ([]fancymwave.Operation, error) {
	var ops []fancymwave.Operation
	for v := range strings.SplitSeq(input, " ") {
		if v == "[oct]" {
			ops = append(ops, fancymwave.Oct)
		} else if v == "[bksp]" {
			ops = append(ops, fancymwave.Bksp)
		} else if v[1] == '/' {
			n, err := strconv.Atoi(v[2 : len(v)-1])
			if err != nil {
				return nil, err
			}
			ops = append(ops, fancymwave.Divide(n))
		} else if v[1] == '*' {
			n, err := strconv.Atoi(v[2 : len(v)-1])
			if err != nil {
				return nil, err
			}
			ops = append(ops, fancymwave.Times(n))
		} else if strings.Contains(v, "->") {
			a, err := strconv.Atoi(v[1:2])
			if err != nil {
				return nil, err
			}
			b, err := strconv.Atoi(v[4:5])
			if err != nil {
				return nil, err
			}
			ops = append(ops, fancymwave.Replace(a, b))
		} else {
			n, err := strconv.Atoi(v[1 : len(v)-1])
			if err != nil {
				return nil, err
			}
			ops = append(ops, fancymwave.Append(n))
		}
	}
	return ops, nil
}
