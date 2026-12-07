package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Ishirui/aoc-2026/internal/aoc"
)

// Idea: classify lights based on "rings"
// Lights with < 4 connections are on the exterior ring (ring 0)
// Lights connected to any light in the exterior ring are on ring 1
// Light connected to any light in ring 1 are on ring 2
// etc.
// Each light has exactly one ring and the center light is the single light in the highest ring
//
// Algorithm:
// 1. Traverse the output and build a map associating each light with all the lights it's connected to
// 2. Build ring0 by getting all keys in that map with less than 4 values
// 3. Build ring1 but getting all lights present in the value of a ring0 light
// 4. In the same way, build ring2, 3, 4 etc. until we hit a ring with exactly one light
// 5. That light is our answer

// 7-8
// 6-9,8
// 1-4,6
// 5-7,6,2
// 9-2,4
// 3-1
// 8-3

func interpretConnectionLine(input string) (int, []int) {
	input = strings.Trim(input, "\n ")
	split_res := strings.Split(input, "-")
	key_s := split_res[0]
	values_s := split_res[1]

	key, _ := strconv.Atoi(key_s)

	s_values := strings.Split(values_s, ",")
	values := make([]int, len(s_values))

	for i, v := range s_values {
		values[i], _ = strconv.Atoi(v)
	}
	return key, values
}

func interpretInstructions(input string) map[int][]int {
	res := make(map[int][]int)
	for line := range strings.Lines(strings.Trim(input, " \n")) {
		key, values := interpretConnectionLine(line)
		res[key] = values
	}
	return res
}

func buildConnectionMap(input map[int][]int) map[int][]int {
	// Get the maximum light: we assume there are no gaps in the numbering
	max_light := -1
	for light, _ := range input {
		max_light = max(light, max_light)
	}
	res := make(map[int]map[int]bool, max_light)

	// Initialize all members of res
	for i := 1; i <= max_light; i++ {
		res[i] = make(map[int]bool, max_light)
	}

	// Build the two-way mapping
	for key, values := range input {
		for _, value := range values {
			res[key][value] = true
			res[value][key] = true
		}
	}

	// Convert the values back to arrays
	newRes := make(map[int][]int, len(res))
	for key, values_map := range res {
		values := make([]int, 0, len(values_map))
		for light, is_connected := range values_map {
			if is_connected {
				values = append(values, light)
			}
		}
		newRes[key] = values
	}
	return newRes
}

func buildRing0(connectionMap map[int][]int, seen map[int]bool) []int {
	res := make([]int, 0, len(connectionMap))
	for light, connections := range connectionMap {
		count := len(connections)
		if count < 4 {
			seen[light] = true
			res = append(res, light)
		}
	}
	return res
}

func buildNextRing(connectionMap map[int][]int, seen map[int]bool, currentRing []int) []int {
	res := make([]int, 0, len(currentRing)) // We know the next ring has to be smaller than the current one
	for _, light := range currentRing {
		connections := connectionMap[light]
		for _, connected_light := range connections {
			if seen[connected_light] {
				continue
			}
			seen[connected_light] = true
			res = append(res, connected_light)
		}
	}
	return res
}

func part1(input string) int {
	connectionMap := buildConnectionMap(interpretInstructions(input))
	seen := make(map[int]bool, len(connectionMap))
	ring := buildRing0(connectionMap, seen)
	for true {
		if len(ring) == 1 {
			break
		}
		ring = buildNextRing(connectionMap, seen, ring)
	}
	return ring[0]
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
