package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Set[T comparable] map[T]struct{}

func main() {
	rules, updates := parse()

	solution1 := part1(rules, updates)
	solution2 := part2(rules, updates)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (rules map[int]Set[int], updates [][]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	rules = make(map[int]Set[int])
	rawRules, rawUpdates, _ := strings.Cut(in, "\n\n")
	for line := range strings.SplitSeq(rawRules, "\n") {
		f := strings.Split(line, "|")
		x, _ := strconv.Atoi(f[0])
		y, _ := strconv.Atoi(f[1])
		if rules[x] == nil {
			rules[x] = make(Set[int])
		}
		rules[x][y] = struct{}{}
	}
	for line := range strings.SplitSeq(rawUpdates, "\n") {
		f := strings.Split(line, ",")
		var update []int
		for _, s := range f {
			n, _ := strconv.Atoi(s)
			update = append(update, n)
		}
		updates = append(updates, update)
	}
	return rules, updates
}

func part1(rules map[int]Set[int], updates [][]int) int {
	result := 0
	for _, update := range updates {
		if isValidUpdate(update, rules) {
			result += update[len(update)/2]
		}
	}
	return result
}

func part2(rules map[int]Set[int], updates [][]int) int {
	result := 0
	for _, update := range updates {
		if isValidUpdate(update, rules) {
			continue
		}
		orderedUpdate := orderUpdate(update, rules)
		result += orderedUpdate[len(orderedUpdate)/2]
	}
	return result
}

func isValidUpdate(update []int, rules map[int]Set[int]) bool {
	for i, n := range update {
		for _, m := range update[i+1:] {
			_, ok := rules[m][n]
			if ok {
				return false
			}
		}
	}
	return true
}

func orderUpdate(update []int, rules map[int]Set[int]) []int {
	var orderedUpdate []int
	for _, n := range update {
		pos := len(orderedUpdate)
		for i, m := range orderedUpdate {
			_, ok := rules[n][m]
			if ok {
				pos = i
				break
			}
		}
		orderedUpdate = slices.Insert(orderedUpdate, pos, n)
	}
	return orderedUpdate
}
