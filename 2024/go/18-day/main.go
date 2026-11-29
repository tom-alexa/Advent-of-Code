package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const WIDTH = 71
const HEIGHT = 71

const CUTOFF = 1024

type Item struct {
	pos   [2]int
	score int
}

func main() {
	corrupted := parse()

	solution1 := part1(corrupted)
	solution2 := part2(corrupted)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d,%d\n", solution2[0], solution2[1])
}

func parse() (corruptedMemory [][2]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		nums := strings.Split(strings.TrimSpace(line), ",")
		x, _ := strconv.Atoi(nums[0])
		y, _ := strconv.Atoi(nums[1])
		corruptedMemory = append(corruptedMemory, [2]int{x, y})
	}
	return corruptedMemory
}

func part1(corrupted [][2]int) int {
	space := createCorruptedSpace(corrupted[:CUTOFF])
	return shortestPath(space)
}

func part2(corrupted [][2]int) [2]int {
	lo, hi := 0, len(corrupted)
	for lo < hi {
		mid := (lo + hi) / 2
		if shortestPath(createCorruptedSpace(corrupted[:mid])) > 0 {
			if lo == mid {
				lo = mid + 1
			} else {
				lo = mid
			}
		} else {
			hi = mid
		}
	}
	return corrupted[lo]
}

func shortestPath(space [][]bool) int {
	start := [2]int{0, 0}
	end := [2]int{WIDTH - 1, HEIGHT - 1}
	q := []Item{{pos: start, score: 0}}
	visited := make([][]bool, HEIGHT)
	for i := range HEIGHT {
		visited[i] = make([]bool, WIDTH)
	}
	visited[start[0]][start[1]] = true
	for len(q) > 0 {
		item := q[0]
		q = q[1:]
		if item.pos == end {
			return item.score
		}
		for _, diff := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			newPos := [2]int{item.pos[0] + diff[0], item.pos[1] + diff[1]}
			if newPos[0] < 0 || newPos[0] >= HEIGHT || newPos[1] < 0 || newPos[1] >= WIDTH {
				continue
			}
			if space[newPos[0]][newPos[1]] || visited[newPos[0]][newPos[1]] {
				continue
			}
			visited[newPos[0]][newPos[1]] = true
			q = append(q, Item{pos: newPos, score: item.score + 1})
		}
	}
	return -1
}

func createCorruptedSpace(corrupted [][2]int) [][]bool {
	memory := make([][]bool, HEIGHT)
	for i := range HEIGHT {
		memory[i] = make([]bool, WIDTH)
	}
	for _, cor := range corrupted {
		memory[cor[1]][cor[0]] = true
	}
	return memory
}
