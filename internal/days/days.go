// Package days provides a registry of solvers for each day of the Advent of Code challenge.
package days

import (
	"fmt"
	"path/filepath"

	"github.com/exilesprx/aoc2026/internal/aoc"
	"github.com/exilesprx/aoc2026/internal/day1"
)

type Solution struct {
	solve aoc.Solver
	day   int
}

func (s Solution) Solve() (int, error) {
	return s.solve(filepath.Join("internal", dayPath(s.day), "puzzle.txt"))
}

func solutions() map[int]Solution {
	return map[int]Solution{
		1: {solve: day1.Solve, day: 1},
	}
}

func dayPath(day int) string {
	return fmt.Sprintf("day%d", day)
}

func Get(day int) (Solution, error) {
	solutions := solutions()
	daySolution, ok := solutions[day]
	if !ok {
		return Solution{}, fmt.Errorf("no solver registered for day %d", day)
	}

	return daySolution, nil
}
