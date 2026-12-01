package day01

import (
	"strconv"

	"github.com/kingkero/adventofcode/2026/go/util"
)

func Part01(input []string) string {
	idsToUsage := make(map[uint64]uint)

	for _, line := range input {
		id := util.ParseUint64(line)
		if _, exists := idsToUsage[id]; exists {
			idsToUsage[id]++
		} else {
			idsToUsage[id] = 1
		}
	}

	largest := getLargest(idsToUsage)
	delete(idsToUsage, largest)

	secondLargest := getLargest(idsToUsage)
	delete(idsToUsage, secondLargest)

	thirdLargest := getLargest(idsToUsage)
	delete(idsToUsage, thirdLargest)

	return strconv.FormatUint(largest*secondLargest*thirdLargest, 10)
}

func getLargest(data map[uint64]uint) uint64 {
	largest := uint(0)
	largestId := uint64(0)

	for id, count := range data {
		if count > largest {
			largestId = id
			largest = count
		}
	}

	return largestId
}

func getSmallest(data map[uint64]uint) uint64 {
	smallest := ^uint(0)
	smallestId := uint64(0)

	for id, count := range data {
		if count < smallest {
			smallestId = id
			smallest = count
		}
	}

	return smallestId
}

func Part02(input []string) string {
	idsToUsage := make(map[uint64]uint)

	for _, line := range input {
		id := util.ParseUint64(line)
		if _, exists := idsToUsage[id]; exists {
			idsToUsage[id]++
		} else {
			idsToUsage[id] = 1
		}
	}

	smallest := getSmallest(idsToUsage)
	delete(idsToUsage, smallest)

	secondSmallest := getSmallest(idsToUsage)
	delete(idsToUsage, secondSmallest)

	thirdSmallest := getSmallest(idsToUsage)
	delete(idsToUsage, thirdSmallest)

	return strconv.FormatUint(smallest*secondSmallest*thirdSmallest, 10)
}
