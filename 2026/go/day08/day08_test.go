package day08

import (
	"testing"

	"github.com/kingkero/adventofcode/2026/go/util"
)

var example = []string{}

func TestPart01(t *testing.T) {
	result := Part01(example)
	if result == util.NotImplemented {
		t.Skip(util.NotImplemented)
	}
	if want := ""; result != want {
		t.Errorf("got %s, want %s", result, want)
	}
}

func TestPart02(t *testing.T) {
	result := Part02(example)
	if result == util.NotImplemented {
		t.Skip(util.NotImplemented)
	}
	if want := ""; result != want {
		t.Errorf("got %s, want %s", result, want)
	}
}
