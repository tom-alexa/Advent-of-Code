package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	arrangement := parse()

	solution1 := part1(arrangement)
	solution2 := part2(arrangement)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (arrangement []int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for number := range strings.FieldsSeq(in) {
		n, _ := strconv.Atoi(number)
		arrangement = append(arrangement, n)
	}
	return arrangement
}

func part1(arrangement []int) int {
	counter := createCounter(arrangement)
	for range 25 {
		counter = blink(counter)
	}
	return calculateStones(counter)
}

func part2(arrangement []int) int {
	counter := createCounter(arrangement)
	for range 75 {
		counter = blink(counter)
	}
	return calculateStones(counter)
}

func blink(counter map[int]int) map[int]int {
	newCounter := make(map[int]int)
	for stone, count := range counter {
		if stone == 0 {
			newCounter[1] += count
			continue
		}
		stringStone := strconv.Itoa(stone)
		if len(stringStone)%2 == 0 {
			n1, _ := strconv.Atoi(stringStone[:len(stringStone)/2])
			n2, _ := strconv.Atoi(stringStone[len(stringStone)/2:])
			newCounter[n1] += count
			newCounter[n2] += count
		} else {
			newCounter[stone*2024] += count
		}
	}
	return newCounter
}

func createCounter(arrangement []int) map[int]int {
	counter := make(map[int]int)
	for _, stone := range arrangement {
		counter[stone]++
	}
	return counter
}

func calculateStones(counter map[int]int) (nStones int) {
	for _, count := range counter {
		nStones += count
	}
	return nStones
}
