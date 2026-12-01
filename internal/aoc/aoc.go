// Package aoc provides small helpers for reading and parsing puzzle inputs.
package aoc

import (
	"os"
	"strconv"
	"strings"
)

// ReadInput returns the content of the file at path, without trailing newlines. It panics on error.
func ReadInput(path string) string {
	data := Must(os.ReadFile(path))
	return strings.TrimRight(string(data), "\n")
}

// Lines splits s on newlines. An empty string yields no lines.
func Lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// Ints returns every integer found in s. A '-' counts as a sign only when not preceded by a digit, so "3-7" yields [3 7].
func Ints(s string) []int {
	var ints []int
	for i := 0; i < len(s); {
		start := i
		if s[i] == '-' && (i == 0 || !isDigit(s[i-1])) {
			i++
		}
		end := i
		for end < len(s) && isDigit(s[end]) {
			end++
		}
		if end == i {
			i = start + 1
			continue
		}
		ints = append(ints, Must(strconv.Atoi(s[start:end])))
		i = end
	}
	return ints
}

// Must returns v, or panics if err is not nil.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}
