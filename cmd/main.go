package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/exilesprx/aoc2026/internal/days"
)

func main() {
	day := flag.Int("day", 1, "Day of the challenge to run")
	flag.Parse()

	solution, err := days.Get(*day)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	result, err := solution.Solve()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(result)
}
