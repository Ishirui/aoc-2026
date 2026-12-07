package main

import (
	"reflect"
	"testing"
)

const example = ``

func TestInterpretConnectionLine(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantKey    int
		wantValues []int
	}{
		{"example1", "7-8", 7, []int{8}},
		{"example2", "3-6,7", 3, []int{6, 7}},
		{"example3", "4-5,6,7,8", 4, []int{5, 6, 7, 8}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotKey, gotValues := interpretConnectionLine(tt.input); gotKey != tt.wantKey || !reflect.DeepEqual(gotValues, tt.wantValues) {
				t.Errorf("interpretConnectionLine(%q) = (%d, %v), want (%d, %v)", tt.input, gotKey, gotValues, tt.wantKey, tt.wantValues)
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
		{"example", example, 0},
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
