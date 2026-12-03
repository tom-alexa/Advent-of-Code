package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()

	grid := parse()

	solution1 := part1(grid)
	solution2 := part2(grid)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

func parse() (grid [][]bool) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		var row []bool
		for _, c := range line {
			if c == '#' {
				row = append(row, true)
			} else {
				row = append(row, false)
			}
		}
		grid = append(grid, row)
	}
	return grid
}

func part1(grid [][]bool) (total int) {
	for i := range len(grid) - 1 {
		for j := range len(grid[i]) - 1 {
			for k := 1; i+k < len(grid) && j+k < len(grid[i]); k++ {
				if grid[i][j] && grid[i+k][j] && grid[i][j+k] && grid[i+k][j+k] {
					total++
				}
			}
		}
	}
	return total
}

func part2(grid [][]bool) (total int) {
	for i := range len(grid) - 1 {
		for j := range len(grid[i]) - 1 {
			if !tree(i, j, grid) {
				continue
			}
			for k := i + 1; k < len(grid); k++ {
				for l := 0; l <= j; l++ {
					d1 := k - i
					d2 := j - l
					if tree(k, l, grid) && tree(k+d2, l+d1, grid) && tree(i+d2, j+d1, grid) {
						total++
					}
				}
			}
		}
	}
	return total
}

func tree(i, j int, grid [][]bool) bool {
	if i >= len(grid) || j >= len(grid[i]) {
		return false
	}
	return grid[i][j]
}
