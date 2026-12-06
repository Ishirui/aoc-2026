package main

import "testing"

const example = ``

func TestSwitchNum(t *testing.T) {
	tests := []struct {
		name  string
		input int
		numA  int
		numB  int
		want  int
	}{
		{"example1", 123456789, 2, 9, 193456789},
		{"example2", 0, 0, 9, 9},
		{"example3", 1234, 0, 9, 1234},
		{"example3", 81, 1, 9, 89},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := switchNum(tt.input, tt.numA, tt.numB); got != tt.want {
				t.Errorf("switchNum(%d, %d, %d) = %d, want %d", tt.input, tt.numA, tt.numB, got, tt.want)
			}
		})
	}
}

func TestOctalNum(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"example1", 123, 173},
		{"example2", 173, 255},
		{"example3", 0, 0},
		{"example4", 5, 5},
		{"example5", 9, 11},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := octalNum(tt.input); got != tt.want {
				t.Errorf("octalNum(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example", "[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example", "[9] [*9] [/2] [1->9] [oct] [bksp]", 35332647},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}
