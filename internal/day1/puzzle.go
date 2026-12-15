// Package day1 provides the solution for Day 1 of the Advent of Code challenge.
package day1

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func Solve(f string) (int, error) {
	file, err := os.Open(f)
	if err != nil {
		return 0, fmt.Errorf("could not open file %s", f)
	}
	defer func() { _ = file.Close() }()
	lines := bufio.NewScanner(file)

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
