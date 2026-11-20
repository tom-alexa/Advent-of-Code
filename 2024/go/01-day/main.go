package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	left, right := parse()

	solution1 := part1(left, right)
	solution2 := part2(left, right)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (left, right []int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := string(raw)
	for line := range strings.SplitSeq(in, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		l, err := strconv.Atoi(f[0])
		if err != nil {
			panic(err)
		}
		r, err := strconv.Atoi(f[1])
		if err != nil {
			panic(err)
		}
		left = append(left, l)
		right = append(right, r)
	}
	return left, right
}

func part1(left, right []int) int {
	slices.Sort(left)
	slices.Sort(right)

	sum := 0
	for i := range left {
		sum += max(left[i]-right[i], right[i]-left[i])
	}
	return sum
}

func part2(left, right []int) int {
	counts := make(map[int]int, len(left))
	for _, n := range left {
		counts[n]++
	}

	score := 0
	for _, n := range right {
		score += n * counts[n]
	}
	return score
}
