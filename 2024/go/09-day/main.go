package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Set[T comparable] map[T]bool

func main() {
	diskMap := parse()

	solution1 := part1(diskMap)
	solution2 := part2(diskMap)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (diskMap []int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for _, c := range in {
		n, _ := strconv.Atoi(string(c))
		diskMap = append(diskMap, n)
	}
	return diskMap
}

func part1(diskMap []int) int {
	fileBlocks := createFileBlocks(diskMap)
	fileBlocks = moveFileBlocksToLeft(fileBlocks)
	return calculateChecksum(fileBlocks)
}

func part2(diskMap []int) int {
	fileBlocks, freeSpace := splitToFileBlocksAndFreeSpace(diskMap)
	fileBlocks, freeSpace = moveFilesToLeft(fileBlocks, freeSpace)
	disk := mergeFileBlocksAndFreeSpace(fileBlocks, freeSpace)
	return calculateChecksum(disk)
}

func createFileBlocks(diskMap []int) (fileBlocks []int) {
	for i, n := range diskMap {
		for range n {
			if i%2 == 0 {
				fileBlocks = append(fileBlocks, i/2)
			} else {
				fileBlocks = append(fileBlocks, -1)
			}
		}
	}
	return fileBlocks
}

func moveFileBlocksToLeft(fileBlocks []int) []int {
	lastMoved := -1
	for i := len(fileBlocks) - 1; i > lastMoved; i-- {
		n := fileBlocks[i]
		if n < 0 {
			continue
		}
		for j := lastMoved + 1; j < len(fileBlocks) && j < i; j++ {
			if fileBlocks[j] < 0 {
				fileBlocks[j] = fileBlocks[i]
				fileBlocks[i] = -1
				lastMoved = j
				break
			}
		}
	}
	return fileBlocks
}

func moveFilesToLeft(fileBlocks [][2]int, freeSpace []int) ([][2]int, []int) {
	moved := make(Set[int])
	for i := 0; i < len(fileBlocks); i++ {
		index := len(fileBlocks) - 1 - i
		block := fileBlocks[index]
		if moved[block[1]] {
			continue
		}
		for j, space := range freeSpace {
			if index <= j {
				break
			}
			if block[0] > space {
				continue
			}
			fileBlocks = slices.Delete(fileBlocks, index, index+1)
			fileBlocks = slices.Insert(fileBlocks, j+1, block)
			freeSpace = slices.Insert(freeSpace, j, 0)
			freeSpace[j+1] -= block[0]
			if index == len(freeSpace)-1 {
				freeSpace = slices.Delete(freeSpace, index, index+1)
			} else {
				freeSpace[index] += freeSpace[index+1] + block[0]
				freeSpace = slices.Delete(freeSpace, index+1, index+2)
			}

			moved[block[1]] = true
			i--
			break
		}
	}
	return fileBlocks, freeSpace
}

func calculateChecksum(fileBlocks []int) int {
	checksum := 0
	for i, block := range fileBlocks {
		if block > 0 {
			checksum += i * block
		}
	}
	return checksum
}

func splitToFileBlocksAndFreeSpace(diskMap []int) (fileBlocks [][2]int, freeSpace []int) {
	for i, n := range diskMap {
		if i%2 == 0 {
			fileBlocks = append(fileBlocks, [2]int{n, i / 2})
		} else {
			freeSpace = append(freeSpace, n)
		}
	}
	return fileBlocks, freeSpace
}

func mergeFileBlocksAndFreeSpace(fileBlocks [][2]int, freeSpace []int) (disk []int) {
	freeSpace = append(freeSpace, 0)
	for i := range len(fileBlocks) {
		s := fileBlocks[i]
		for range s[0] {
			disk = append(disk, s[1])
		}
		for range freeSpace[i] {
			disk = append(disk, -1)
		}
	}
	return disk
}
