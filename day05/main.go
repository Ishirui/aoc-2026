package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

// Algo: compute all possible numbers with 3 operations from the set given in input
// Then sum them up ?
// Idea: create a function for each possible operation, then build a map of available operations to functions
// Then do a triple nested loop IG. We need to remove duplicates.

func appendNum(input int, num int) int {
	return input*10 + num
}

func multNum(input int, num int) int {
	return input * num
}

func divNum(input int, num int) int {
	return input / num
}

// Assumption: n >= 0
func PowInts(x int, n int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}
	y := PowInts(x, n/2)
	if n%2 == 0 {
		return y * y
	}
	return x * y * y
}

func switchNum(input int, numA int, numB int) int {
	size := len(strconv.Itoa(input))
	divisor := PowInts(10, size-1)
	res := 0
	remainder := input
	for range size {
		col_value := remainder / divisor
		remainder = remainder % divisor
		if col_value == numA {
			col_value = numB
		}
		res += divisor * col_value
		divisor /= 10
	}
	return res
}

func octalNum(input int) int {
	// I'll just cheat and use strconv lol
	res, _ := strconv.ParseInt(strconv.FormatInt(int64(input), 8), 10, 32)
	return int(res)
}

func bkspNum(input int) int {
	return input / 10
}

func noop(input int) int {
	return input
}

func capTo4Digits(f func(int) int) func(int) int {
	return func(input int) int {
		res := f(input)
		if res > 9999 {
			return input
		}
		return res
	}
}

func parseOperations(input string) ([]func(int) int, []string) {
	opcodes := strings.Split(input, " ")
	res := make([]func(int) int, len(opcodes)+1)
	labels := make([]string, len(opcodes)+1)
	for i, opcode := range opcodes {
		labels[i+1] = opcode
		if strings.Contains(opcode, "bksp") {
			res[i+1] = bkspNum
			continue
		}
		if strings.Contains(opcode, "oct") {
			res[i+1] = octalNum
			continue
		}
		if strings.Contains(opcode, "->") {
			numA, _ := strconv.Atoi(string(opcode[1]))
			numB, _ := strconv.Atoi(string(opcode[4]))
			f := func(input int) int {
				return switchNum(input, numA, numB)
			}
			res[i+1] = f
			continue
		}
		if strings.Contains(opcode, "*") {
			num, _ := strconv.Atoi(string(opcode[2]))
			f := func(input int) int {
				return multNum(input, num)
			}
			res[i+1] = f
			continue
		}
		if strings.Contains(opcode, "/") {
			num, _ := strconv.Atoi(string(opcode[2]))
			f := func(input int) int {
				return divNum(input, num)
			}
			res[i+1] = f
			continue
		}
		// Last possible case: appendNum
		num, _ := strconv.Atoi(string(opcode[1]))
		f := func(input int) int {
			return appendNum(input, num)
		}
		res[i+1] = f
	}
	res[0] = noop
	labels[0] = ""
	return res, labels
}

func part1(input string) int {
	operations, labels := parseOperations(input)
	values := make(map[int]bool)
	for i, op1 := range operations {
		for j, op2 := range operations {
			for k, op3 := range operations {
				r1 := op1(0)
				r2 := op2(r1)
				r3 := op3(r2)
				fmt.Printf("%s %s %s | 0 -> %d -> %d -> %d\n", labels[i], labels[j], labels[k], r1, r2, r3)
				values[r3] = true
			}
		}
	}
	res := 0
	for key, _ := range values {
		fmt.Println(key)
		res += key
	}
	return res
}

func exploreInput(input int, seen_values map[int]bool, operations []func(int) int) {
	seen_values[input] = true
	for _, op := range operations {
		res := op(input)
		if seen_values[res] {
			continue
		}
		exploreInput(res, seen_values, operations)
	}
}

func part2(input string) int {
	operations, _ := parseOperations(input)
	for i, op := range operations {
		operations[i] = capTo4Digits(op)
	}
	seen_values := make(map[int]bool)
	exploreInput(0, seen_values, operations)
	res := 0
	for key, _ := range seen_values {
		fmt.Println(key)
		res += key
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
