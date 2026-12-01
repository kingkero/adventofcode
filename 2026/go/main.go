package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"text/tabwriter"
	"time"

	"github.com/echojc/aocutil"
	"github.com/kingkero/adventofcode/2026/go/day01"
	"github.com/kingkero/adventofcode/2026/go/day02"
	"github.com/kingkero/adventofcode/2026/go/day03"
	"github.com/kingkero/adventofcode/2026/go/day04"
	"github.com/kingkero/adventofcode/2026/go/day05"
	"github.com/kingkero/adventofcode/2026/go/day06"
	"github.com/kingkero/adventofcode/2026/go/day07"
	"github.com/kingkero/adventofcode/2026/go/day08"
	"github.com/kingkero/adventofcode/2026/go/day09"
	"github.com/kingkero/adventofcode/2026/go/day10"
	"github.com/kingkero/adventofcode/2026/go/day11"
	"github.com/kingkero/adventofcode/2026/go/day12"
	"github.com/kingkero/adventofcode/2026/go/util"
)

const year = 2026

type Day func([]string) (string, string)

var days = []Day{
	day01.Solve,
	day02.Solve,
	day03.Solve,
	day04.Solve,
	day05.Solve,
	day06.Solve,
	day07.Solve,
	day08.Solve,
	day09.Solve,
	day10.Solve,
	day11.Solve,
	day12.Solve,
}

func main() {
	only := flag.Int("day", 0, "run only this day (1-12)")
	flag.Parse()

	i, err := aocutil.NewInputFromFile("session_id")
	if err != nil {
		log.Fatal(err)
	}

	writer := tabwriter.NewWriter(os.Stdout, 1, 1, 4, ' ', 0)

	for key, day := range days {
		number := key + 1
		if *only != 0 && *only != number {
			continue
		}
		if !unlocked(number) {
			continue
		}
		solveDay(i, writer, number, day)
	}

	if err = writer.Flush(); err != nil {
		log.Fatal(err)
	}
}

// unlocked reports whether the puzzle is released (midnight EST = 05:00 UTC).
func unlocked(day int) bool {
	return time.Now().After(time.Date(year, time.December, day, 5, 0, 0, 0, time.UTC))
}

func solveDay(i *aocutil.Input, writer *tabwriter.Writer, number int, day Day) {
	lines, err := i.Strings(year, number)
	if err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	result01, result02 := day(lines)
	elapsed := time.Since(start)

	// skip days that are not started yet
	if result01 == util.NotImplemented && result02 == util.NotImplemented {
		return
	}

	if _, err := fmt.Fprintf(writer, "Day %d:\t%v\t%v\ttook %v\n", number, result01, result02, elapsed); err != nil {
		log.Fatal(err)
	}
}
