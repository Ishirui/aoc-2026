package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

func formatInput(input string) (int, string) {
	row_length := strings.Index(input, "\n")
	output := strings.Replace(input, "\n", "", -1)
	return row_length, output
}

func buildTreeMatrix(input string, row_length int) [][]bool {
	length := len(input)
	res := make([][]bool, length/row_length)
	pos := 0
	col := 0
	for pos < len(input) {
		row := make([]bool, row_length)
		for i := range row_length {
			curr := input[pos]
			row[i] = (curr == '#')
			pos += 1
		}
		res[col] = row
		col += 1
	}
	return res
}

func checkSquares(trees [][]bool, row_length int, row int, col int) int {
	if !trees[row][col] {
		return 0
	}
	max_offset := row_length - col - 1
	res := 0
	for offset := 1; offset <= max_offset; offset++ {
		// break if we try to go out of bounds
		if row+offset >= row_length || col+offset >= row_length {
			break
		}
		// Here both are in bounds
		if !trees[row+offset][col] {
			continue
		}
		if !trees[row][col+offset] {
			continue
		}
		if !trees[row+offset][col+offset] {
			continue
		}
		// If we get here, all four corners are trees, add 1
		res += 1
	}
	return res
}

// Algorithm:
// 1. Iterate over all cells in the matrix. Skip if false
// 2. When true, check if this is a top left corner of a square
// 3. Try with sidelength=1,2..(row_length - col) (the maximum possible side length for a square starting here)
func part1(input string) int {
	res := 0
	row_length, formatted_input := formatInput(input)
	trees := buildTreeMatrix(formatted_input, row_length)
	for row := range row_length - 1 { // Can never start a square on the last edge
		for col := range row_length - 1 {
			num := checkSquares(trees, row_length, row, col)
			if num > 0 {
				fmt.Printf("Found %d squares at %d,%d\n", num, row, col)
			}
			res += num
		}
	}
	return res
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
