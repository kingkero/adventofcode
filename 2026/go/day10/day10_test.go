package day10

import (
	"os"
	"strings"
	"testing"

	"github.com/kingkero/adventofcode/2026/go/util"
)

var example = []string{}

func TestExampleSolve(t *testing.T) {
	first, second := Solve(example)
	if first == util.NotImplemented && second == util.NotImplemented {
		t.Skip(util.NotImplemented)
	}
	if want := ""; first != want {
		t.Errorf("part 1: got %s, want %s", first, want)
	}
	if want := ""; second != want {
		t.Errorf("part 2: got %s, want %s", second, want)
	}
}

func TestRealSolve(t *testing.T) {
	data, err := os.ReadFile("../2026_10.txt")
	if err != nil {
		t.Skip("puzzle input not available")
	}

	first, second := Solve(strings.Split(strings.TrimSpace(string(data)), "\n"))
	if first == util.NotImplemented && second == util.NotImplemented {
		t.Skip(util.NotImplemented)
	}
	if want := ""; first != want {
		t.Errorf("part 1: got %s, want %s", first, want)
	}
	if want := ""; second != want {
		t.Errorf("part 2: got %s, want %s", second, want)
	}
}
