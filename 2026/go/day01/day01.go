package day01

import (
	"sort"
	"strconv"

	"github.com/kingkero/adventofcode/2026/go/util"
)

type item struct {
	id    uint64
	total uint
}

func Solve(input []string) (string, string) {
	idsToUsage := make(map[uint64]uint)

	for _, line := range input {
		id := util.ParseUint64(line)
		if _, exists := idsToUsage[id]; exists {
			idsToUsage[id]++
		} else {
			idsToUsage[id] = 1
		}
	}

	found := make([]item, 0, len(idsToUsage))
	for id, count := range idsToUsage {
		found = append(found, item{id, count})
	}

	sort.Slice(found, func(i, j int) bool {
		return found[i].total > found[j].total
	})

	length := len(found)

	return strconv.FormatUint(found[0].id*found[1].id*found[2].id, 10),
		strconv.FormatUint(found[length-1].id*found[length-2].id*found[length-3].id, 10)
}

func Part01(input []string) string {
	first, _ := Solve(input)

	return first
}

func Part02(input []string) string {
	_, second := Solve(input)

	return second
}
