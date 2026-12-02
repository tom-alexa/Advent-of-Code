package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()

	input := parse() // TODO: Change number of variables

	solution1 := part1(input)
	solution2 := part2(input)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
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
