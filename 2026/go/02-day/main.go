package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()

	program := parse()

	waypoints := createWaypoints()
	solution1 := part1(program, waypoints)
	solution2 := part2(program, waypoints)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

func parse() string {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	return in
}

func part1(program string, waypoints map[rune]int) int {
	cur := 0
	for _, c := range program {
		next := waypoints[c]
		index := (cur % 6)
		if next <= index {
			next += 6
		}
		cur += next - index
	}
	return cur
}

func part2(program string, waypoints map[rune]int) int {
	counter := makeCounter(program)
	cur := 0
	for len(counter) > 0 {
		best := -1
		var waypoint rune
		for c := range waypoints {
			if counter[c] == 0 {
				continue
			}
			next := waypoints[c]
			index := (cur % 6)
			if next <= cur%6 {
				next += 6
			}
			d := next - index
			if best < 0 || d > best {
				best = d
				waypoint = c
			}
		}
		cur += best + 6*counter[waypoint] - 1
		delete(counter, waypoint)
	}
	return cur
}

func makeCounter(program string) map[rune]int {
	counter := make(map[rune]int)
	for _, c := range program {
		_, ok := counter[c]
		if !ok {
			counter[c] = 0
		}
		counter[c]++
	}
	return counter
}

func createWaypoints() map[rune]int {
	w := make(map[rune]int)
	for i, c := range "roygbv" {
		w[c] = i
	}
	return w
}
