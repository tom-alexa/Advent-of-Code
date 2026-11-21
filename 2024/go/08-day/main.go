package main

import (
	"fmt"
	"os"
	"strings"
)

type Set[T comparable] map[T]bool

func main() {
	antennas, size := parse()

	solution1 := part1(antennas, size)
	solution2 := part2(antennas, size)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (antennas map[rune]Set[[2]int], size [2]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	antennas = make(map[rune]Set[[2]int])
	in := strings.TrimSpace(string(raw))
	for i, line := range strings.Split(in, "\n") {
		size[0] = i + 1
		size[1] = len(line)
		for j, c := range strings.TrimSpace(line) {
			if c == '.' {
				continue
			}
			pos := [2]int{i, j}
			if antennas[c] == nil {
				antennas[c] = make(Set[[2]int])
			}
			antennas[c][pos] = true
		}
	}
	return antennas, size
}

func part1(antennas map[rune]Set[[2]int], size [2]int) int {
	locations := make(Set[[2]int])
	for frequency := range antennas {
		for posA := range antennas[frequency] {
			for posB := range antennas[frequency] {
				locations = updateLocationsPart1(posA, posB, locations, size)
			}
		}
	}
	return len(locations)
}

func part2(antennas map[rune]Set[[2]int], size [2]int) int {
	locations := make(Set[[2]int])
	for frequency := range antennas {
		for posA := range antennas[frequency] {
			for posB := range antennas[frequency] {
				locations = updateLocationsPart2(posA, posB, locations, size)
			}
		}
	}
	return len(locations)
}

func updateLocationsPart1(posA, posB [2]int, locations Set[[2]int], size [2]int) Set[[2]int] {
	if posA == posB {
		return locations
	}
	diff := [2]int{posA[0] - posB[0], posA[1] - posB[1]}
	newPos1 := [2]int{posA[0] + diff[0], posA[1] + diff[1]}
	newPos2 := [2]int{posB[0] - diff[0], posB[1] - diff[1]}
	newPos := [2][2]int{newPos1, newPos2}
	for i := range 2 {
		pos := newPos[i]
		if pos[0] < 0 || pos[0] >= size[0] || pos[1] < 0 || pos[1] >= size[1] {
			continue
		}
		locations[pos] = true
	}
	return locations
}

func updateLocationsPart2(posA, posB [2]int, locations Set[[2]int], size [2]int) Set[[2]int] {
	if posA == posB {
		return locations
	}
	diff := [2]int{posA[0] - posB[0], posA[1] - posB[1]}
	diffs := [2][2]int{diff, {-diff[0], -diff[1]}}
	positions := [2][2]int{posA, posB}
	for i := range 2 {
		diff = diffs[i]
		position := positions[i]
		for j := 0; ; j++ {
			pos := [2]int{position[0] + j*diff[0], position[1] + j*diff[1]}
			if pos[0] < 0 || pos[0] >= size[0] || pos[1] < 0 || pos[1] >= size[1] {
				break
			}
			locations[pos] = true
		}
	}
	return locations
}
