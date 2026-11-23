package main

import (
	"fmt"
	"os"
	"strings"
)

type Set[T comparable] map[T]bool

func main() {
	gardenPlots := parse()

	regions := calculateAreasAndPerimetersAndSides(gardenPlots)
	solution1 := calculatePrice(regions, true)
	solution2 := calculatePrice(regions, false)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (gardenPlots [][]rune) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		row := []rune(strings.TrimSpace(line))
		gardenPlots = append(gardenPlots, row)
	}
	return gardenPlots
}

func calculateAreasAndPerimetersAndSides(gardenPlots [][]rune) map[int][]int {
	regions := make(map[int][]int)
	visited := make(Set[[2]int])
	nextID := 0
	for i := range gardenPlots {
		for j := range gardenPlots[i] {
			if !visited[[2]int{i, j}] {
				var corners [2]int
				regions[nextID], corners = findRegion([2]int{i, j}, gardenPlots, visited)
				regions[nextID] = append(regions[nextID], corners[0]-corners[1]/3*2)
				nextID++
			}
		}
	}
	return regions
}

func findRegion(pos [2]int, gardenPlots [][]rune, visited Set[[2]int]) ([]int, [2]int) {
	garden := gardenPlots[pos[0]][pos[1]]
	corners := calculateCorners(pos, gardenPlots)
	region := []int{1, 0}
	visited[pos] = true
	for _, diff := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
		neighbourPos := [2]int{pos[0] + diff[0], pos[1] + diff[1]}
		if neighbourPos[0] < 0 || neighbourPos[0] >= len(gardenPlots) || neighbourPos[1] < 0 || neighbourPos[1] >= len(gardenPlots[pos[0]]) {
			region[1]++
			continue
		}
		neighbour := gardenPlots[neighbourPos[0]][neighbourPos[1]]
		if neighbour == garden {
			if !visited[neighbourPos] {
				areaAndPerimeter, nextCorners := findRegion(neighbourPos, gardenPlots, visited)
				region[0] += areaAndPerimeter[0]
				region[1] += areaAndPerimeter[1]
				corners[0] += nextCorners[0]
				corners[1] += nextCorners[1]
			}
		} else {
			region[1]++
		}
	}
	return region, corners
}

func calculateCorners(pos [2]int, gardenPlots [][]rune) (corners [2]int) {
	for _, diff := range [][2]int{{-1, -1}, {-1, 0}, {0, -1}, {0, 0}} {
		nOutOfBounds := 0
		nSameNeighbours := 0
		isDiagonal := false
		diagonal := [2]int{pos[0] + (diff[0]+1)*2 - 1, pos[1] + (diff[1]+1)*2 - 1}
		for _, nextDiff := range [][2]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}} {
			p := [2]int{pos[0] + diff[0] + nextDiff[0], pos[1] + diff[1] + nextDiff[1]}
			if p == pos {
				continue
			}
			if isOutOfBounds(p, gardenPlots) {
				nOutOfBounds++
				continue
			}
			if gardenPlots[p[0]][p[1]] == gardenPlots[pos[0]][pos[1]] {
				nSameNeighbours++
				if p == diagonal {
					isDiagonal = true
				}
			}
		}
		if (nOutOfBounds == 3) || (nOutOfBounds == 2 && nSameNeighbours == 0) || (nSameNeighbours%2 == 0) || (isDiagonal && nSameNeighbours < 3) {
			corners[0] += 1
		}
		if nSameNeighbours == 2 {
			corners[1]++
		}
	}
	return corners
}

func calculatePrice(regions map[int][]int, perimeter bool) (price int) {
	for _, region := range regions {
		if perimeter {
			price += region[0] * region[1]
		} else {
			price += region[0] * region[2]
		}
	}
	return price
}

func isOutOfBounds(pos [2]int, gardenPlots [][]rune) bool {
	if pos[0] < 0 || pos[0] >= len(gardenPlots) || pos[1] < 0 || pos[1] >= len(gardenPlots[pos[0]]) {
		return true
	}
	return false
}
