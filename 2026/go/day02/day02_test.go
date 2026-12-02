package day02

import (
	"os"
	"strings"
	"testing"

	"github.com/kingkero/adventofcode/2026/go/util"
)

var example = []string{"obbvb"}

func TestExampleSolve(t *testing.T) {
	example, _ := Solve([]string{"obbvb"})
	if want := "16"; example != want {
		t.Errorf("first example was %v; want %v", example, want)
	}

	example, _ = Solve([]string{"roygbv"})
	if want := "11"; example != want {
		t.Errorf("second example was %v; want %v", example, want)
	}

	example, _ = Solve([]string{"vbgyor"})
	if want := "30"; example != want {
		t.Errorf("third example was %v; want %v", example, want)
	}

	example, _ = Solve([]string{"vvvvvv"})
	if want := "35"; example != want {
		t.Errorf("fourth example was %v; want %v", example, want)
	}
}

func TestRealSolve(t *testing.T) {
	data, err := os.ReadFile("../2026_2.txt")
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
