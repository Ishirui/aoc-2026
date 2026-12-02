package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

// Pattern: roygbv, so:
// r = 0
// o = 1
// y = 2
// g = 3
// b = 4
// v = 5
// The distance the robot has to travel to go to each node is something like (new_index - current_index) % 6:
// r -> g : (3 - 0) % 6 = 3
// o -> y : (2 - 1) % 6 = 3
// b -> g: (3 - 4) % 6 = -1 % 6 = 5 -> Watch out, this is not the usual behavior of % in go. Use ((a % n) + n) % n to get the positive remainder.
// One snag: g -> g is not zero but 6. We need to consider that 0 % 6 == 6

// TODO: Convert this map lookup to a simple math operation by using each letter's ASCII code
var INDEX_MAP = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func positiveModN(a int, n int) uint {
	return uint(((a % n) + n) % n)
}

func distance(curr rune, next rune) uint {
	if curr == next {
		return 6
	}
	return positiveModN(INDEX_MAP[next]-INDEX_MAP[curr], 6)
}

func part1(input string) int {
	var curr rune = 'r'
	var res uint = 0
	for _, next := range input {
		res += distance(curr, next)
		curr = next
	}
	return int(res)
}

// From a given color, the furthest distance is always itself, then the one just before it etc.
// So, the most distant colors from each color is:
// r -> r,v,b,g,y,o
// o -> o,r,v,b,g,y
// etc.
// Since we start at a red node, the furthest distance we can travel is by traveling to all the rs first, then all the vs, then all the bs etc.
// When we stay in the same color we always travel a distance of 6, when we switch color we travel a distance of positiveModN(new_color, curr_color, 6)
// Algorithm: count the instructions of each color and compute the distance using the above rule

func part2(input string) int {
	colors := make(map[rune]uint)
	for _, n := range input {
		colors[n] += 1
	}
	var sb strings.Builder
	for _, color := range "rvbgyo" {
		colorCount := colors[color]
		sb.WriteString(strings.Repeat(string(color), int(colorCount)))
	}
	return part1(sb.String())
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
