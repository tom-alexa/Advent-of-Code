package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input := parse() // TODO: Change number of variables

	solution1 := part1(input)
	solution2 := part2(input)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (input []int) { // TODO: Change output values
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		fmt.Print(line)
	}
	return input
}

func part1(input []int) int { // TODO: Change input values
	return 1
}

func part2(input []int) int { // TODO: Change input values
	return 2
}
