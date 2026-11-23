package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Set[T comparable] map[T]bool

func main() {
	topographicMap := parse()

	solution1 := part1(topographicMap)
	solution2 := part2(topographicMap)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (topographicMap [][]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		row := make([]int, 0)
		for _, c := range strings.TrimSpace(line) {
			n, _ := strconv.Atoi(string(c))
			row = append(row, n)
		}
		topographicMap = append(topographicMap, row)
	}
	return topographicMap
}

func part1(topographicMap [][]int) (score int) {
	trailheads := findAllTrailheads(topographicMap)
	for i := range len(trailheads) {
		score += calculateTrailheadScore(trailheads[i], topographicMap)
	}
	return score
}

func part2(topographicMap [][]int) (rating int) {
	trailheads := findAllTrailheads(topographicMap)
	saved := make(map[[2]int]int)
	for i := range len(trailheads) {
		rating += findNumberOfTrails(trailheads[i], topographicMap, saved)
	}
	return rating
}

func findAllTrailheads(topographicMap [][]int) (trailheads [][2]int) {
	for i, row := range topographicMap {
		for j, height := range row {
			if height == 0 {
				trailheads = append(trailheads, [2]int{i, j})
			}
		}
	}
	return trailheads
}

func calculateTrailheadScore(trailhead [2]int, topographicMap [][]int) int {
	reached := make(Set[[2]int])
	queue := [][2]int{trailhead}
	for len(queue) > 0 {
		cur := queue[0]
		height := topographicMap[cur[0]][cur[1]]
		queue = queue[1:]
		if height == 9 {
			reached[cur] = true
		}
		for _, diff := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			next := [2]int{cur[0] + diff[0], cur[1] + diff[1]}
			if next[0] < 0 || next[0] >= len(topographicMap) || next[1] < 0 || next[1] >= len(topographicMap[next[0]]) {
				continue
			}
			nextHeight := topographicMap[next[0]][next[1]]
			if nextHeight != height+1 {
				continue
			}
			queue = append(queue, next)
		}
	}
	return len(reached)
}

func findNumberOfTrails(pos [2]int, topographicMap [][]int, saved map[[2]int]int) (nTrails int) {
	height := topographicMap[pos[0]][pos[1]]
	if height == 9 {
		return 1
	}
	savedValue, ok := saved[pos]
	if ok {
		return savedValue
	}
	for _, diff := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
		next := [2]int{pos[0] + diff[0], pos[1] + diff[1]}
		if next[0] < 0 || next[0] >= len(topographicMap) || next[1] < 0 || next[1] >= len(topographicMap[next[0]]) {
			continue
		}
		nextHeight := topographicMap[next[0]][next[1]]
		if nextHeight != height+1 {
			continue
		}
		nTrails += findNumberOfTrails(next, topographicMap, saved)
	}
	saved[pos] = nTrails
	return nTrails
}
