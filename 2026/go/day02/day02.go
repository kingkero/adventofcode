package day02

import (
	"strconv"
	"strings"
)

var pattern = []string{"r", "o", "y", "g", "b", "v"}
var patternLength = len(pattern)

func Part01(input string) string {
	instructions := strings.Split(input, "")

	position := 0

outer:
	for _, instruction := range instructions {
		for i := 1; i <= patternLength; i++ {
			if pattern[(position+i)%patternLength] == instruction {
				position += i
				continue outer
			}
		}
	}

	return strconv.Itoa(position)
}

func Part02(input string) string {
	instructions := strings.Split(input, "")
	counts := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}
	for _, instruction := range instructions {
		counts[instruction]++
	}

	longestWalk := 0
	longestWalk += counts["r"] * 6

	list := pattern[1:]
	for nextWalk := 5; nextWalk > 0; nextWalk-- {
		if len(list) == 0 {
			break
		}

		if counts[list[len(list)-1]] > 0 {
			longestWalk += nextWalk
			longestWalk += (counts[list[len(list)-1]] - 1) * 6
			nextWalk = 6
		}

		list = list[:len(list)-1]
	}

	return strconv.Itoa(longestWalk)
}

func Solve(input []string) (string, string) {
	return Part01(input[0]), Part02(input[0])
}
