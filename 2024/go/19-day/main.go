package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	patters, designs := parse()

	solution1, solution2 := calculateSolutions(patters, designs)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() ([]string, []string) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	l := strings.Split(in, "\n\n")
	patters := strings.Split(strings.TrimSpace(l[0]), ", ")
	designs := strings.Split(strings.TrimSpace(l[1]), "\n")
	return patters, designs
}

func calculateSolutions(patters []string, designs []string) (int, int) {
	saved := make(map[string]int)
	nPossible := 0
	nWays := 0
	for _, design := range designs {
		if p := isPossible(design, patters, saved); p > 0 {
			nPossible++
			nWays += p
		}
	}
	return nPossible, nWays
}

func isPossible(design string, patterns []string, saved map[string]int) int {
	if len(design) == 0 {
		return 1
	}
	v, ok := saved[design]
	if ok {
		return v
	}
	cur := 0
	for _, pattern := range patterns {
		if len(pattern) > len(design) {
			continue
		}
		if design[:len(pattern)] != pattern {
			continue
		}
		if p := isPossible(design[len(pattern):], patterns, saved); p > 0 {
			cur += p
		}
	}
	saved[design] = cur
	return cur
}
