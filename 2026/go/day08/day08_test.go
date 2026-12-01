package day08

import (
	"testing"

	"github.com/kingkero/adventofcode/2026/go/util"
)

var example = []string{}

func TestSolve(t *testing.T) {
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
