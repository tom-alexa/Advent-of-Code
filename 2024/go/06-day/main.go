package main

import (
	"fmt"
	"maps"
	"os"
	"strings"
)

type Set[T comparable] map[T]bool

func main() {
	obstacles, guard, size := parse()

	solution1 := part1(obstacles, guard, size)
	solution2 := part2(obstacles, guard, size)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (obstacles Set[[2]int], guard [2]int, size [2]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	obstacles = make(Set[[2]int])
	for i, line := range strings.Split(in, "\n") {
		size[0] = i + 1
		size[1] = len(line)
		for j := range line {
			pos := [2]int{i, j}
			switch line[j] {
			case '#':
				obstacles[pos] = true
			case '^':
				guard = pos
			}
		}
	}
	return obstacles, guard, size
}

func part1(obstacles Set[[2]int], guard [2]int, size [2]int) int {
	direction := 0
	visited := make(Set[[2]int])
	visited[guard] = true
	for {
		newPos, ok := getNewPos(direction, guard, size)
		if !ok {
			break
		}
		if obstacles[newPos] {
			direction = (direction + 1) % 4
			continue
		}
		visited[newPos] = true
		guard = newPos
	}
	return len(visited)
}

func part2(obstacles Set[[2]int], guard [2]int, size [2]int) int {
	nPositions := 0
	direction := 0
	usedPos := make(Set[[2]int])
	usedPos[guard] = true
	visited := make(Set[int])
	visited[magicNumber(guard, direction)] = true
	for {
		newPos, ok := getNewPos(direction, guard, size)
		if !ok {
			break
		}
		if obstacles[newPos] {
			direction = (direction + 1) % 4
			continue
		}
		if usedPos[newPos] {
			guard = newPos
			continue
		}
		index := magicNumber(guard, direction)
		visited[index] = true
		usedPos[newPos] = true
		obstacles[newPos] = true
		if isCyclic(obstacles, guard, direction, size, maps.Clone(visited)) {
			nPositions++
		}
		delete(obstacles, newPos)
		guard = newPos
	}
	return nPositions
}
func isCyclic(
	obstacles Set[[2]int], guard [2]int, direction int, size [2]int, visited Set[int],
) bool {
	for {
		newPos, ok := getNewPos(direction, guard, size)
		if !ok {
			return false
		}
		if obstacles[newPos] {
			direction = (direction + 1) % 4
			continue
		}
		index := magicNumber(newPos, direction)
		if visited[index] {
			return true
		}
		visited[index] = true
		guard = newPos
	}
}

func getNewPos(direction int, pos [2]int, size [2]int) ([2]int, bool) {
	newPos := pos
	switch direction {
	case 0:
		newPos[0] -= 1
	case 1:
		newPos[1] += 1
	case 2:
		newPos[0] += 1
	case 3:
		newPos[1] -= 1
	}
	if newPos[0] < 0 || newPos[0] >= size[0] || newPos[1] < 0 || newPos[1] >= size[1] {
		return pos, false
	}
	return newPos, true
}

func magicNumber(pos [2]int, direction int) int {
	return pos[0]*1000000 + pos[1]*10 + direction
}
