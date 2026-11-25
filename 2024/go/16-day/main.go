package main

import (
	"container/heap"
	"fmt"
	"os"
	"slices"
	"strings"
)

type State struct {
	pos       [2]int
	direction [2]int
}

type QueueItem struct {
	score int
	tiles [][2]int
	state State
}

type PriorityQueue []QueueItem

func (q *PriorityQueue) Len() int           { return len(*q) }
func (q *PriorityQueue) Less(i, j int) bool { return (*q)[i].score < (*q)[j].score }
func (q *PriorityQueue) Swap(i, j int)      { (*q)[i], (*q)[j] = (*q)[j], (*q)[i] }
func (q *PriorityQueue) Pop() any {
	n := len(*q) - 1
	item := (*q)[n]
	*q = (*q)[:n]
	return item
}
func (q *PriorityQueue) Push(item any) { *q = append(*q, item.(QueueItem)) }

func main() {
	maze := parse()

	solution1 := part1(maze)
	solution2 := part2(maze)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (maze [][]rune) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		row := []rune(strings.TrimSpace(line))
		maze = append(maze, row)
	}
	return maze
}

func part1(maze [][]rune) int {
	v, _ := runQueue(maze)
	return v
}

func part2(maze [][]rune) int {
	_, v := runQueue(maze)
	return v
}

func runQueue(maze [][]rune) (int, int) {
	start := findTile('S', maze)
	visited := make(map[State]int)
	q := PriorityQueue{}
	bestScore := -1
	finished := make([]QueueItem, 0)
	heap.Push(&q, QueueItem{score: 0, tiles: [][2]int{start}, state: State{pos: start, direction: [2]int{0, 1}}})
	for q.Len() > 0 {
		item := heap.Pop(&q).(QueueItem)
		state := item.state
		v, ok := visited[state]
		if ok && v < item.score {
			continue
		}
		visited[state] = item.score
		value := maze[state.pos[0]][state.pos[1]]
		if value == 'E' {
			if bestScore < 0 {
				bestScore = item.score
			}
			if item.score > bestScore {
				break
			}
			finished = append(finished, item)
		}
		nextStates := getNextStates(state, maze)
		for _, nextState := range nextStates {
			nextValue := maze[nextState.pos[0]][nextState.pos[1]]
			if nextValue == '#' {
				continue
			}
			changeScore := 1
			if state.pos == nextState.pos {
				changeScore = 1000
			}
			heap.Push(&q, QueueItem{state: nextState, score: item.score + changeScore, tiles: append(slices.Clone(item.tiles), nextState.pos)})
		}
	}
	unique := make(map[[2]int]bool)
	for _, f := range finished {
		for _, p := range f.tiles {
			unique[p] = true
		}
	}
	return bestScore, len(unique)
}

func getNextStates(state State, maze [][]rune) (nextStates []State) {
	nextStates = append(nextStates, State{pos: [2]int{state.pos[0] + state.direction[0], state.pos[1] + state.direction[1]}, direction: state.direction})
	var direction [2]int
	switch state.direction {
	case [2]int{1, 0}:
		direction = [2]int{0, 1}
	case [2]int{0, 1}:
		direction = [2]int{-1, 0}
	case [2]int{-1, 0}:
		direction = [2]int{0, -1}
	default:
		direction = [2]int{1, 0}
	}
	nextStates = append(nextStates, State{pos: state.pos, direction: direction})
	switch state.direction {
	case [2]int{1, 0}:
		direction = [2]int{0, -1}
	case [2]int{0, 1}:
		direction = [2]int{1, 0}
	case [2]int{-1, 0}:
		direction = [2]int{0, 1}
	default:
		direction = [2]int{-1, 0}
	}
	nextStates = append(nextStates, State{pos: state.pos, direction: direction})
	return nextStates
}

func findTile(tile rune, maze [][]rune) [2]int {
	for i, row := range maze {
		for j, c := range row {
			if c == tile {
				return [2]int{i, j}
			}
		}
	}
	return [2]int{-1, -1}
}

func cloneMaze(maze [][]rune) (cloned [][]rune) {
	for _, row := range maze {
		newRow := slices.Clone(row)
		cloned = append(cloned, newRow)
	}
	return cloned
}
