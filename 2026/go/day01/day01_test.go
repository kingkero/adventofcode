package day01

import "testing"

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

func TestSolve(t *testing.T) {
	first, second := Solve(example)
	if want := "186276"; first != want {
		t.Errorf("part 1: got %s, want %s", first, want)
	}
	if want := "193050"; second != want {
		t.Errorf("part 2: got %s, want %s", second, want)
	}
}
