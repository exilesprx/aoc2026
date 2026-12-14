// Package day1 provides the solution for Day 1 of the Advent of Code challenge.
package day1

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/exilesprx/aoc2026/internal/utils"
)

func Solve(f string) (int, error) {
	lines, err := utils.ReadLines(f)
	if err != nil {
		return 0, fmt.Errorf("failed to read lines from file %s: %v", f, err)
	}
	defer func() { _ = lines.Close() }()

	list := map[int]int{}
	for lines.Scan() {
		line := lines.Text()
		n, err := strconv.Atoi(line)
		if err != nil {
			return 0, fmt.Errorf("failed to convert line to integer: %v", err)
		}
		list[n]++
	}

	sorted := slices.SortedFunc(maps.Keys(list), func(a int, b int) int {
		return cmp.Compare(list[a], list[b])
	})
	result := sorted[0] * sorted[1] * sorted[2]

	return result, nil
}
