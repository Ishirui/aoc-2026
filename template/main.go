package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

func part1(input string) int {
	return 0
}

func part2(input string) int {
	return 0
}

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	input := aoc.ReadInput(path)

	for i, solve := range []func(string) int{part1, part2} {
		start := time.Now()
		answer := solve(input)
		fmt.Printf("Part %d: %d (%s)\n", i+1, answer, time.Since(start))
	}
}
