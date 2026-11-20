package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	reports := parse()

	solution1 := part1(reports)
	solution2 := part2(reports)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (reports [][]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := string(raw)
	for line := range strings.SplitSeq(in, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		report := make([]int, len(f))
		for i, s := range f {
			n, err := strconv.Atoi(s)
			if err != nil {
				panic(err)
			}
			report[i] = n
		}
		reports = append(reports, report)
	}
	return reports

}

func part1(reports [][]int) int {
	nSafe := 0
	for i := range len(reports) {
		safe, _ := isSafe(reports[i])
		if safe {
			nSafe++
		}
	}
	return nSafe
}

func part2(reports [][]int) int {
	nSafe := 0
	for i := range len(reports) {
		safe, index := isSafe(reports[i])
		if safe {
			nSafe++
			continue
		}
		for _, j := range []int{0, index - 1, index} {
			safe, _ = isSafe(slices.Delete(slices.Clone(reports[i]), j, j+1))
			if safe {
				nSafe++
				break
			}
		}
	}
	return nSafe
}

func isSafe(report []int) (bool, int) {
	increasing := report[0] < report[1]
	for i := range len(report) {
		if i == 0 {
			continue
		}
		var diff int
		if increasing {
			diff = report[i] - report[i-1]
		} else {
			diff = report[i-1] - report[i]
		}
		if diff > 3 || diff <= 0 {
			return false, i
		}
	}
	return true, 0
}
