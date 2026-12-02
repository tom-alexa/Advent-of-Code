package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Array [][2]int

func (a *Array) Len() int           { return len(*a) }
func (a *Array) Less(i, j int) bool { return (*a)[i][0] <= (*a)[j][0] }
func (a *Array) Swap(i, j int)      { (*a)[i], (*a)[j] = (*a)[j], (*a)[i] }

func main() {
	start := time.Now()

	ids := parse()

	counter := makeCounter(ids)
	solution1 := part1(counter)
	solution2 := part2(counter)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

func parse() (ids []int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		n, _ := strconv.Atoi(line)
		ids = append(ids, n)
	}
	return ids
}

func part1(counter Array) int {
	s := len(counter)
	return counter[s-1][1] * counter[s-2][1] * counter[s-3][1]
}

func part2(counter Array) int {
	return counter[0][1] * counter[1][1] * counter[2][1]
}

func makeCounter(ids []int) (a Array) {
	counterIds := make(map[int]int)
	for _, n := range ids {
		_, ok := counterIds[n]
		if !ok {
			counterIds[n] = len(a)
			a = append(a, [2]int{0, n})
		}
		a[counterIds[n]][0]++
	}
	sort.Sort(&a)
	return a
}
