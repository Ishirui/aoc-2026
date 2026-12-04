package main

import "testing"

const example1 = "rgbrgbrgbr"
const example2 = "?rv"
const example3 = "o??v???y"
const example4 = "??bg?v??"
const example5 = "??b?????"
const example6 = "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"

func TestTryMatchPrefix(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		prefix_len int
		want_bool  bool
		want_str   string
	}{
		{"example1.1", example1, 1, false, ""},
		{"example1.2", example1, 2, false, ""},
		{"example1.3", example1, 3, true, "rgb"},
		{"example1.4", example1, 9, true, "rgbrgbrgb"},
		{"example2.1", example2, 1, false, ""},
		{"example2.2", example2, 2, true, "vr"},
		{"example3.1", example3, 5, true, "o?yv?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if b, s := tryMatchPrefix(tt.input, tt.prefix_len); b != tt.want_bool || s != tt.want_str {
				t.Errorf("tryMatchPrefix() = %t,%s, want %t,%s", b, s, tt.want_bool, tt.want_str)
			}
		})
	}
}

const example = ``

func TestGetMinInstructions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"example1", example1, 3},
		{"example2", example2, 2},
		{"example3", example3, 5},
		{"example4", example4, 4},
		{"example5", example5, 1},
		{"example6", example6, 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getMinInstructions(tt.input); got != tt.want {
				t.Errorf("getMinInstructions() = %d, want %d", got, tt.want)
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
