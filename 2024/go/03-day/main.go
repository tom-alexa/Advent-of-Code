package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func main() {
	input := parse()

	solution1 := part1(input)
	solution2 := part2(input)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() string {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func part1(input string) int {
	result := 0
	re := regexp.MustCompile(`mul\((\d{1,3}),(\d{1,3})\)`)
	for _, m := range re.FindAllStringSubmatch(input, -1) {
		x, _ := strconv.Atoi(m[1])
		y, _ := strconv.Atoi(m[2])
		result += x * y
	}
	return result
}

func part2(input string) int { // TODO: Change input values
	result := 0
	enabled := true
	var re = regexp.MustCompile(`mul\((\d{1,3}),(\d{1,3})\)|do\(\)|don't\(\)`)
	for _, m := range re.FindAllStringSubmatch(input, -1) {
		switch m[0] {
		case "do()":
			enabled = true
		case "don't()":
			enabled = false
		default:
			if enabled {
				x, _ := strconv.Atoi(m[1])
				y, _ := strconv.Atoi(m[2])
				result += x * y
			}
		}
	}
	return result
}
