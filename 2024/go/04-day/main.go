package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input := parse()

	solution1 := part1(input)
	solution2 := part2(input)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (input []string) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := string(raw)
	for line := range strings.SplitSeq(in, "\n") {
		input = append(input, line)
	}
	return input
}

func part1(input []string) int {
	appeared := 0
	for i := range input {
		for j := range input[i] {
			letter := string(input[i][j])
			if letter != "X" {
				continue
			}
			appeared += calculateXMASAppearanceFromPositionPart1(i, j, input)
		}
	}
	return appeared
}

func part2(input []string) int {
	appeared := 0
	for i := range input {
		for j := range input[i] {
			letter := string(input[i][j])
			if letter != "A" {
				continue
			}
			appeared += calculateXMASAppearanceFromPositionPart2(i, j, input)
		}
	}
	return appeared
}

func calculateXMASAppearanceFromPositionPart1(i, j int, input []string) int {
	appeared := 0
	for _, diff := range [][]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}} {
		valid := true
		nexti, nextj := i, j
		for _, needToBe := range []string{"M", "A", "S"} {
			nexti += diff[0]
			nextj += diff[1]
			if nexti < 0 || nexti >= len(input) || nextj < 0 || nextj >= len(input[nexti]) {
				valid = false
				break
			}
			if string(input[nexti][nextj]) != needToBe {
				valid = false
				break
			}
		}
		if valid {
			appeared++
		}
	}
	return appeared
}

func calculateXMASAppearanceFromPositionPart2(i, j int, input []string) int {
	for _, pair := range [][][]int{{{-1, -1}, {1, 1}}, {{-1, 1}, {1, -1}}} {
		containsM, containsS := false, false
		for _, diff := range pair {
			nexti, nextj := i+diff[0], j+diff[1]
			if nexti < 0 || nexti >= len(input) || nextj < 0 || nextj >= len(input[nexti]) {
				return 0
			}
			switch string(input[nexti][nextj]) {
			case "M":
				containsM = true
			case "S":
				containsS = true
			default:
				return 0
			}
		}
		if (!containsM) || (!containsS) {
			return 0
		}
	}
	return 1
}
