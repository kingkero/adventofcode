package day02

import (
	"strconv"
	"strings"

	"github.com/kingkero/adventofcode/2026/go/util"
)

func Part01(input string) string {
	pattern := strings.Split("roygbv", "")
	patternLength := len(pattern)

	instructions := strings.Split(input, "")

	position := 0
	totalWalked := 0

outer:
	for _, instruction := range instructions {
		for i := 1; i <= patternLength; i++ {
			if pattern[(position+i)%patternLength] == instruction {
				position += i
				totalWalked += i
				continue outer
			}
		}
	}

	return strconv.Itoa(totalWalked)
}

func Solve(input []string) (string, string) {
	return Part01(input[0]), util.NotImplemented
}
