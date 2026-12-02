package main

import "testing"

const example = ``

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"roygbv", "roygbv", 11},
		{"vbgyor", "vbgyor", 30},
		{"vvvvvv", "vvvvvv", 35},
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
		{"rybryb", "rybryb", 32},
		{"vrvbvg", "vrvbvg", 33},
		{"groovyyoyo", "groovyyoyo", 55},
		{"roygbvroygbvroygbv", "roygbvroygbvroygbv", 103},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}
