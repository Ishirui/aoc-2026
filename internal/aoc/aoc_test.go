package aoc

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReadInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("a\nb\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, want := ReadInput(path), "a\nb"; got != want {
		t.Errorf("ReadInput() = %q, want %q", got, want)
	}
}

func TestLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single", "abc", []string{"abc"}},
		{"multiple", "a\nb\nc", []string{"a", "b", "c"}},
		{"keeps blank lines", "a\n\nb", []string{"a", "", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Lines(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestInts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []int
	}{
		{"empty", "", nil},
		{"no numbers", "abc", nil},
		{"spaces", "1 22 333", []int{1, 22, 333}},
		{"negatives", "x=-5, y=10", []int{-5, 10}},
		{"ranges are not negatives", "3-7", []int{3, 7}},
		{"multiline", "1,2\n3,4", []int{1, 2, 3, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Ints(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Ints(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestMust(t *testing.T) {
	if got := Must(42, nil); got != 42 {
		t.Errorf("Must() = %d, want 42", got)
	}

	defer func() {
		if recover() == nil {
			t.Error("Must() with error did not panic")
		}
	}()
	Must(0, errors.New("boom"))
}
