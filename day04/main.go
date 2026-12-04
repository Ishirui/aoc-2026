package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

// Algorithm:
// Find the longest pattern, starting at position 0 (since the beginning does not get cut off)
// That when repeated creates the full input
// So: iterate up to len(input), that represents the length of the test pattern
// Repeat the pattern k times such that pattern_length*k is just above len(input)
// Check if the input is a prefix of the repeat pattern

func tryMatchPrefix(input string, prefix_len int) (bool, string) {
	raw_prefix := input[:prefix_len]
	required_repeats := len(input)/prefix_len + 1
	// Take a note of all the wildcards
	wildcards := make(map[int]byte, prefix_len)
	for i, v := range raw_prefix {
		if v == '?' {
			wildcards[i] = '?'
		}
	}
	// Try and assign each wildcard
	for pos, _ := range wildcards {
		for repeat := range required_repeats {
			attempt_pos := pos + prefix_len*repeat
			// Break if we attempt to check something out of the input bounds
			if attempt_pos >= len(input) {
				break
			}
			// Check what the value we're attempting to match with is
			attempt_value := input[attempt_pos]
			// If it's another ? we don't care
			if attempt_value == '?' {
				continue
			}
			// If it's a real value we do care
			// If the wildcard has already been assigned to another value, then it's impossible, try again
			if wildcards[pos] != '?' && wildcards[pos] != attempt_value {
				return false, ""
			}
			wildcards[pos] = attempt_value
		}
	}
	// Build the pattern
	builder := strings.Builder{}
	for i, v := range raw_prefix {
		if v == '?' {
			builder.WriteByte(wildcards[i])
		} else {
			builder.WriteByte(byte(v))
		}
	}
	pattern := builder.String()
	// Check that the repeated pattern does actually fill in the input
	for i, v := range pattern {
		if v == '?' {
			continue
		}
		for repeat := range required_repeats {
			attempt_pos := i + repeat*len(pattern)
			if attempt_pos >= len(input) {
				break
			}
			attempt_value := input[attempt_pos]
			if attempt_value == '?' {
				continue
			}
			if attempt_value != byte(v) {
				return false, ""
			}
		}
	}
	return true, pattern
}

func getMinInstructions(input string) int {
	res := len(input)
	for prefix_len := 1; prefix_len < len(input); prefix_len++ {
		works, _ := tryMatchPrefix(input, prefix_len)
		if works {
			res = min(prefix_len, res)
			break
		}
	}
	return res
}

func part1(input string) int {
	res := 0
	for line := range strings.Lines(input) {
		res += getMinInstructions(strings.Trim(line, "\n"))
	}
	return res
}

func part2(input string) int {
	full_input := strings.ReplaceAll(input, "\n", "")
	return getMinInstructions(full_input)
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
