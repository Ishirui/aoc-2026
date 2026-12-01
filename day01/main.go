package main

import (
	"fmt"
	"math"
	"os"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

func maxKeyInMap(s map[int]int, ignoreKeys map[int]bool) int {
	maxValue := 0
	maxKey := -1
	for i, n := range s {
		ignore, _ := ignoreKeys[i]
		if ignore {
			continue
		}
		if n > maxValue {
			maxValue = n
			maxKey = i
		}
	}
	return maxKey
}

func minKeyInMap(s map[int]int, ignoreKeys map[int]bool) int {
	minValue := math.MaxInt
	minKey := -1
	for i, n := range s {
		ignore, _ := ignoreKeys[i]
		if ignore {
			continue
		}
		if n < minValue {
			minValue = n
			minKey = i
		}
	}
	return minKey
}

func part1(input string) int {
	nums := aoc.Ints(input)
	buckets := make(map[int]int, len(nums))
	for _, n := range nums {
		buckets[n] += 1
	}
	res := 1
	ignored := make(map[int]bool)
	for i := 0; i < 3; i++ {
		biggest := maxKeyInMap(buckets, ignored)
		res *= biggest
		ignored[biggest] = true
		fmt.Println(biggest)
	}
	return res
}

func part2(input string) int {
	nums := aoc.Ints(input)
	buckets := make(map[int]int, len(nums))
	for _, n := range nums {
		buckets[n] += 1
	}
	res := 1
	ignored := make(map[int]bool)
	for i := 0; i < 3; i++ {
		biggest := minKeyInMap(buckets, ignored)
		res *= biggest
		ignored[biggest] = true
		fmt.Println(biggest)
	}
	return res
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
