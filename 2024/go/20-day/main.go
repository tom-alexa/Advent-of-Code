package main

import (
	"fmt"
	"os"
	"strings"
)

const MINIMAL_SAVE = 100

type Set[T comparable] map[T]bool

type State struct {
	pos   [2]int
	score int
}

func main() {
	track := parse()

	solution1 := part1(track)
	solution2 := part2(track)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (track [][]rune) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		track = append(track, []rune(line))
	}
	return track
}

func part1(track [][]rune) (n int) {
	course := getCourse(track)
	return calculateCheats(course, 2)
}

func part2(track [][]rune) int {
	course := getCourse(track)
	return calculateCheats(course, 20)
}

func calculateCheats(course [][2]int, n int) (nCheats int) {
	for i, p := range course[:len(course)-MINIMAL_SAVE] {
		minIndex := i + MINIMAL_SAVE + 1
		for j, q := range course[minIndex:] {
			if m := manhatton(p, q); m <= n && j+1-m >= 0 {
				nCheats++
			}
		}
	}
	return nCheats
}

func manhatton(p, q [2]int) int {
	return max(p[0]-q[0], q[0]-p[0]) + max(p[1]-q[1], q[1]-p[1])
}

func getCourse(track [][]rune) [][2]int {
	start := findTile('S', track)
	q := []State{{pos: start, score: 0}}
	visited := make(Set[[2]int])
	visited[start] = true
	prev := make(map[[2]int][2]int)
	for len(q) > 0 {
		item := q[0]
		q = q[1:]
		pos := item.pos
		c := track[pos[0]][pos[1]]
		if c == 'E' {
			return recreateCourse(start, pos, prev, item.score+1)
		}
		for _, diff := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			newPos := [2]int{pos[0] + diff[0], pos[1] + diff[1]}
			newC := track[newPos[0]][newPos[1]]
			if newC == '#' || visited[newPos] {
				continue
			}
			visited[newPos] = true
			q = append(q, State{pos: newPos, score: item.score + 1})
			prev[newPos] = pos
		}
	}
	return [][2]int{}
}

func recreateCourse(start, end [2]int, prev map[[2]int][2]int, length int) [][2]int {
	track := make([][2]int, length)
	pos := end
	for l := length - 1; l != 0; l-- {
		track[l] = pos
		pos = prev[pos]
	}
	track[0] = start
	return track
}

func findTile(tile rune, track [][]rune) [2]int {
	for i := range track {
		for j := range track[i] {
			if tile == track[i][j] {
				return [2]int{i, j}
			}
		}
	}
	return [2]int{-1, -1}
}
