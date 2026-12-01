package main

import (
	"fmt"
	"math"
	"os"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

func extremeKeyInMap(s map[int]uint, ignoreKeys map[int]bool, min bool) int {
	var extremeValue uint = 0
	if min {
		extremeValue = math.MaxInt
	}
	extremeKey := -1
	for i, n := range s {
		ignore, _ := ignoreKeys[i]
		if ignore {
			continue
		}
		if (min && n < extremeValue) || (!min && n > extremeValue) {
			extremeValue = n
			extremeKey = i
		}
	}
	return extremeKey
}

func getFrequencies(nums []int) map[int]uint {
	buckets := make(map[int]uint, len(nums))
	for _, n := range nums {
		buckets[n] += 1
	}
	return buckets
}

func getNExtreme(freqs map[int]uint, n uint, min bool) []int {
	ignored := make(map[int]bool, n)
	res := make([]int, n)

	for i := range n {
		extreme := extremeKeyInMap(freqs, ignored, min)
		res[i] = extreme
		ignored[extreme] = true
	}
	return res
}

func arrayProduct(arr []int) int {
	res := 1
	for _, n := range arr {
		res *= n
	}
	return res
}

func part1(input string) int {
	nums := aoc.Ints(input)
	freqs := getFrequencies(nums)
	extremes := getNExtreme(freqs, 3, false)
	return arrayProduct(extremes)
}

func part2(input string) int {
	nums := aoc.Ints(input)
	freqs := getFrequencies(nums)
	extremes := getNExtreme(freqs, 3, true)
	return arrayProduct(extremes)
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
