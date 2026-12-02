package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const NTH_SECRET_NUMBER = 2000

type Set[T comparable] map[T]bool

func main() {
	numbers := parse()

	solution1 := part1(numbers)
	solution2 := part2(numbers)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (numbers []int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		n, _ := strconv.Atoi(line)
		numbers = append(numbers, n)
	}
	return numbers
}

func part1(numbers []int) (total int) {
	for _, n := range numbers {
		total += calculateSecretNumber(n, NTH_SECRET_NUMBER)
	}
	return total
}

func part2(numbers []int) (best int) {
	changes := calculateChanges(numbers)
	for _, score := range changes {
		if score > best {
			best = score
		}
	}
	return best
}

func calculateChanges(numbers []int) map[[4]int]int {
	changes := make(map[[4]int]int)
	for _, n := range numbers {
		var ch [4]int
		seqChanges := make(Set[[4]int])
		sequence := make([]int, NTH_SECRET_NUMBER+1)
		sequence[0] = n % 10
		for j := range NTH_SECRET_NUMBER {
			n = calculateSecretNumber(n, 1)
			sequence[j+1] = n % 10
			change := sequence[j] - sequence[j+1]
			ch[0], ch[1], ch[2], ch[3] = ch[1], ch[2], ch[3], change
			if j < 3 {
				continue
			}
			_, ok := seqChanges[ch]
			if !ok {
				changes[ch] += sequence[j+1]
				seqChanges[ch] = true
			}
		}
	}
	return changes
}

func calculateSecretNumber(n int, k int) int {
	if k == 0 {
		return n
	}
	n ^= n * 64
	n %= 16777216
	n ^= n / 32
	n %= 16777216
	n ^= n * 2048
	n %= 16777216
	return calculateSecretNumber(n, k-1)
}
