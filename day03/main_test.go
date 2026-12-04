package main

import (
	"reflect"
	"testing"
)

func TestBuildTreeMatrix(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		row_length int
		want       [][]bool
	}{
		{"example1", "#...#...............#...#", 5, [][]bool{{true, false, false, false, true}, {false, false, false, false, false}, {false, false, false, false, false}, {false, false, false, false, false}, {true, false, false, false, true}}},
		{"example2", ".#..#...........#..#.....", 5, [][]bool{{false, true, false, false, true}, {false, false, false, false, false}, {false, false, false, false, false}, {false, true, false, false, true}, {false, false, false, false, false}}},
		{"example3", "#..#.##..##.#..#", 4, [][]bool{{true, false, false, true}, {false, true, true, false}, {false, true, true, false}, {true, false, false, true}}},
		{"example4", "#...#...........#...#.......#...#...........#...#", 7, [][]bool{{true, false, false, false, true, false, false}, {false, false, false, false, false, false, false}, {false, false, true, false, false, false, true}, {false, false, false, false, false, false, false}, {true, false, false, false, true, false, false}, {false, false, false, false, false, false, false}, {false, false, true, false, false, false, true}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildTreeMatrix(tt.input, tt.row_length); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s failed", tt.name)
			}
		})
	}
}

const ex1 = `#...#
.....
.....
.....
#...#`

const ex2 = `.#..#
.....
.....
.#..#
.....`

const ex3 = `#.###
.##.#
##.##
.#.#.
.##.#`

const ex4 = `#...#
.....
..#.#
.....
#.#.#`

const ex5 = `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

const ex6 = `.##..
.##.#
.....
#.##.
..##.`

const ex7 = `#.#.#
.....
#.#.#
.....
#.#.#`

const ex8 = `#####
#####
#####
#####
#####`

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example1", ex1, 1},
		{"example2", ex2, 1},
		{"example3", ex3, 1},
		{"example4", ex4, 2},
		{"example5", ex5, 2},
		{"example6", ex6, 2},
		{"example7", ex7, 5},
		{"example8", ex8, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %d, want %d", got, tt.want)
			}
		})
	}
}

const example = ``

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example", example, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}
