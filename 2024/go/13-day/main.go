package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Machine struct{ ax, ay, bx, by, px, py int }

const offset = 10000000000000

func main() {
	machines := parse()

	solution1 := part1(machines)
	solution2 := part2(machines)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (machines []Machine) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	var numRe = regexp.MustCompile(`\d+`)
	in := strings.TrimSpace(string(raw))
	for block := range strings.SplitSeq(in, "\n\n") {
		nums := numRe.FindAllString(block, -1)
		var n [6]int
		for i, s := range nums {
			n[i], _ = strconv.Atoi(s)
		}
		machines = append(machines, Machine{n[0], n[1], n[2], n[3], n[4], n[5]})
	}
	return machines
}

func part1(machines []Machine) (tokens int) {
	for _, machine := range machines {
		a, b, _ := solve(machine)
		if a <= 100 && b <= 100 {
			tokens += 3*a + b
		}
	}
	return tokens
}

func part2(machines []Machine) (tokens int) {
	for _, machine := range machines {
		machine.px += offset
		machine.py += offset
		a, b, _ := solve(machine)
		tokens += 3*a + b
	}
	return tokens
}

func solve(m Machine) (a, b int, ok bool) {
	det := m.ax*m.by - m.bx*m.ay
	if det == 0 {
		return 0, 0, false // none or many solutions
	}
	na := m.px*m.by - m.py*m.bx
	nb := m.py*m.ax - m.px*m.ay
	if na%det != 0 || nb%det != 0 {
		return 0, 0, false // solution are not whole numbers
	}
	a, b = na/det, nb/det
	if a < 0 || b < 0 {
		return 0, 0, false // solution are not positive numbers
	}
	return a, b, true
}
