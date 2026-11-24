package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	warehouse, moves := parse()

	solution1 := part1(warehouse, moves)
	solution2 := part2(warehouse, moves)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (warehouse [][]rune, moves []rune) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	parts := strings.Split(in, "\n\n")
	for line := range strings.SplitSeq(strings.TrimSpace(parts[0]), "\n") {
		warehouse = append(warehouse, []rune(strings.TrimSpace(line)))
	}
	for line := range strings.SplitSeq(strings.TrimSpace(parts[1]), "\n") {
		for _, move := range strings.TrimSpace(line) {
			moves = append(moves, move)
		}
	}
	return warehouse, moves
}

func part1(warehouse [][]rune, moves []rune) int {
	warehouse = cloneWarehouse(warehouse)
	robot := findRobot(warehouse)
	for _, move := range moves {
		robot, warehouse = makeMove(robot, move, warehouse)
	}
	return calculateGPSCoordinates(warehouse)
}

func part2(warehouse [][]rune, moves []rune) int {
	warehouse = scaleWarehouse(warehouse)
	robot := findRobot(warehouse)
	for _, move := range moves {
		robot, warehouse = makeMove(robot, move, warehouse)
	}
	return calculateGPSCoordinates(warehouse)
}

func findRobot(warehouse [][]rune) [2]int {
	for i, row := range warehouse {
		for j, c := range row {
			if c == '@' {
				return [2]int{i, j}
			}
		}
	}
	return [2]int{0, 0}
}

func makeMove(robot [2]int, move rune, warehouse [][]rune) ([2]int, [][]rune) {
	var direction [2]int
	switch move {
	case '^':
		direction = [2]int{-1, 0}
	case 'v':
		direction = [2]int{1, 0}
	case '<':
		direction = [2]int{0, -1}
	case '>':
		direction = [2]int{0, 1}
	}
	newPos := [2]int{robot[0] + direction[0], robot[1] + direction[1]}
	switch warehouse[newPos[0]][newPos[1]] {
	case '.':
		warehouse[robot[0]][robot[1]] = '.'
		warehouse[newPos[0]][newPos[1]] = '@'
		robot = newPos
	case 'O':
		robot, warehouse = moveBoxesPart1(direction, robot, warehouse)
	case '[', ']':
		robot, warehouse = moveBoxesPart2(direction, robot, warehouse)
	case '#':
	}
	return robot, warehouse
}

func moveBoxesPart1(direction [2]int, robot [2]int, warehouse [][]rune) ([2]int, [][]rune) {
	newPos := [2]int{robot[0] + direction[0], robot[1] + direction[1]}
	nextPos := newPos
	for stop := false; !stop; {
		switch warehouse[nextPos[0]][nextPos[1]] {
		case '.':
			warehouse[robot[0]][robot[1]] = '.'
			warehouse[newPos[0]][newPos[1]] = '@'
			warehouse[nextPos[0]][nextPos[1]] = 'O'
			robot = newPos
			stop = true
		case 'O':
			nextPos = [2]int{nextPos[0] + direction[0], nextPos[1] + direction[1]}
		case '#':
			stop = true
		}
	}
	return robot, warehouse
}

func moveBoxesPart2(direction [2]int, robot [2]int, warehouse [][]rune) ([2]int, [][]rune) {
	newPos := [2]int{robot[0] + direction[0], robot[1] + direction[1]}
	nextPos := newPos

	if !canBoxBeMoved(direction, nextPos, warehouse, make(map[[2]int]bool)) {
		return robot, warehouse
	}

	if direction[0] != 0 {
		return moveBoxesVertically(direction, robot, warehouse)
	}
	return moveBoxesHorizontally(direction, robot, warehouse)
}

func canBoxBeMoved(direction [2]int, pos [2]int, warehouse [][]rune, saved map[[2]int]bool) bool {
	v, ok := saved[pos]
	if ok {
		return v
	}
	var otherPos [2]int
	switch warehouse[pos[0]][pos[1]] {
	case '.':
		return true
	case '#':
		return false
	case '[':
		otherPos = [2]int{pos[0], pos[1] + 1}
	case ']':
		otherPos = [2]int{pos[0], pos[1] - 1}
	}
	nextPos := [2]int{pos[0] + direction[0], pos[1] + direction[1]}
	if !canBoxBeMoved(direction, nextPos, warehouse, saved) {
		saved[pos] = false
		return false
	}
	if direction[0] != 0 {
		otherNextPos := [2]int{otherPos[0] + direction[0], otherPos[1] + direction[1]}
		if !canBoxBeMoved(direction, otherNextPos, warehouse, saved) {
			saved[pos] = false
			return false
		}
	}
	saved[pos] = true
	return true
}

func moveBoxesVertically(direction [2]int, pos [2]int, warehouse [][]rune) ([2]int, [][]rune) {
	var otherPos [2]int
	nextPos := [2]int{pos[0] + direction[0], pos[1] + direction[1]}
	switch warehouse[pos[0]][pos[1]] {
	case '@':
		_, warehouse = moveBoxesVertically(direction, nextPos, warehouse)
		warehouse[nextPos[0]][nextPos[1]] = '@'
		warehouse[pos[0]][pos[1]] = '.'
		return nextPos, warehouse
	case '.':
		return pos, warehouse
	case '[':
		otherPos = [2]int{pos[0], pos[1] + 1}
	case ']':
		otherPos = [2]int{pos[0], pos[1] - 1}
	}
	otherNextPos := [2]int{otherPos[0] + direction[0], otherPos[1] + direction[1]}
	_, warehouse = moveBoxesVertically(direction, nextPos, warehouse)
	_, warehouse = moveBoxesVertically(direction, otherNextPos, warehouse)
	warehouse[nextPos[0]][nextPos[1]] = warehouse[pos[0]][pos[1]]
	warehouse[otherNextPos[0]][otherNextPos[1]] = warehouse[otherPos[0]][otherPos[1]]
	warehouse[pos[0]][pos[1]] = '.'
	warehouse[otherPos[0]][otherPos[1]] = '.'
	return pos, warehouse
}

func moveBoxesHorizontally(direction [2]int, robot [2]int, warehouse [][]rune) ([2]int, [][]rune) {
	warehouse[robot[0]][robot[1]] = '.'
	nextPos := [2]int{robot[0] + direction[0], robot[1] + direction[1]}
	robot = nextPos
	for last := '@'; last != '.'; {
		tmp := warehouse[nextPos[0]][nextPos[1]]
		warehouse[nextPos[0]][nextPos[1]] = last
		last = tmp
		nextPos = [2]int{nextPos[0] + direction[0], nextPos[1] + direction[1]}
	}
	return robot, warehouse
}

func calculateGPSCoordinates(warehouse [][]rune) (sum int) {
	for i, row := range warehouse {
		for j, c := range row {
			if c == 'O' || c == '[' {
				sum += i*100 + j
			}
		}
	}
	return sum
}

func cloneWarehouse(warehouse [][]rune) [][]rune {
	newWarehouse := make([][]rune, len(warehouse))
	for i, row := range warehouse {
		newWarehouse[i] = slices.Clone(row)
	}
	return newWarehouse
}

func scaleWarehouse(warehouse [][]rune) [][]rune {
	newWarehouse := make([][]rune, len(warehouse))
	for i, row := range warehouse {
		newRow := make([]rune, len(row)*2)
		for j, c := range row {
			switch c {
			case '@':
				newRow[j*2] = '@'
				newRow[j*2+1] = '.'
			case '.':
				newRow[j*2] = '.'
				newRow[j*2+1] = '.'
			case '#':
				newRow[j*2] = '#'
				newRow[j*2+1] = '#'
			case 'O':
				newRow[j*2] = '['
				newRow[j*2+1] = ']'
			}
		}
		newWarehouse[i] = newRow
	}
	return newWarehouse
}
