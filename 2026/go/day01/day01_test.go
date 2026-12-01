package day01

import (
	"os"
	"strings"
	"testing"
)

var example = []string{"57",
	"57",
	"55",
	"57",
	"76",
	"78",
	"57",
	"45",
	"43",
	"78",
	"43",
	"76",
	"43",
	"78",
	"57",
	"45",
	"57",
	"76",
	"43",
	"43",
	"76"}

func TestExampleSolve(t *testing.T) {
	first, second := Solve(example)
	if want := "186276"; first != want {
		t.Errorf("part 1: got %s, want %s", first, want)
	}
	if want := "193050"; second != want {
		t.Errorf("part 2: got %s, want %s", second, want)
	}
}

func TestRealSolve(t *testing.T) {
	data, err := os.ReadFile("../2026_1.txt")
	if err != nil {
		t.Skip("puzzle input not available")
	}

	first, second := Solve(strings.Split(strings.TrimSpace(string(data)), "\n"))
	if want := "147517440"; first != want {
		t.Errorf("part 1: got %s, want %s", first, want)
	}
	if want := "333520242"; second != want {
		t.Errorf("part 2: got %s, want %s", second, want)
	}
}
