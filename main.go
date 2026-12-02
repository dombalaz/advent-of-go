package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/dombalaz/advent-of-go/core"
	"github.com/dombalaz/advent-of-go/y2015"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("invalid number of arguments")
		os.Exit(1)
	}
	year, _ := strconv.Atoi(os.Args[1])
	day, _ := strconv.Atoi(os.Args[2])
	filename := os.Args[3]
	bytes, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("failed to read from file: %v", err)
		os.Exit(1)
	}

	s := strings.TrimSpace(string(bytes))

	var r1, r2 string

	if sol, ok := solutions[puzzle{year, day}]; ok {
		var err error
		r1, err = sol.P1(s)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if sol.P2 != nil {
			r2, err = sol.P2(s)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}
	} else if year == core.Year15 {
		i1, i2 := y2015.SolveD01(strings.NewReader(s))
		r1 = strconv.FormatInt(int64(i1), 10)
		r2 = strconv.FormatInt(int64(i2), 10)
	} else {
		solver := core.NewProblemSolver(core.Year(year), core.Day(day))
		if solver == nil {
			fmt.Printf("failed to create a solver for day: %v", day)
			os.Exit(1)
		}

		ctx := context.Background()

		var err error

		r1, err = solver.SolveP1(ctx, strings.NewReader(s))
		if err != nil {
			fmt.Println(err)
			return
		}
		r2, err = solver.SolveP2(ctx, strings.NewReader(s))
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	fmt.Println("========== p1 ==========")
	fmt.Println(r1)
	fmt.Println("========== p2 ==========")
	fmt.Println(r2)
	fmt.Println("========================")
}
