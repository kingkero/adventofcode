package day01

import (
	"testing"

	"github.com/kingkero/adventofcode/2026/go/util"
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

func TestPart01(t *testing.T) {
	result := Part01(example)
	if result == util.NotImplemented {
		t.Skip(util.NotImplemented)
	}
	if want := "186276"; result != want {
		t.Errorf("got %s, want %s", result, want)
	}
}

func TestPart02(t *testing.T) {
	result := Part02(example)
	if result == util.NotImplemented {
		t.Skip(util.NotImplemented)
	}
	if want := "193050"; result != want {
		t.Errorf("got %s, want %s", result, want)
	}
}
