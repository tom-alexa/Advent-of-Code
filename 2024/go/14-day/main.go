package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Robot struct{ px, py, vx, vy int }

const WIDTH = 101
const HEIGHT = 103
const SECONDS = 100

func main() {
	robots := parse()

	solution1 := part1(robots)
	solution2 := part2(robots)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (robots []Robot) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	var numRe = regexp.MustCompile(`-?\d+`)
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		nums := numRe.FindAllString(line, -1)
		var n [4]int
		for i, s := range nums {
			n[i], _ = strconv.Atoi(s)
		}
		robots = append(robots, Robot{n[0], n[1], n[2], n[3]})
	}

	return robots
}

func part1(robots []Robot) int {
	var quadrant [4]int
	robots = moveNSeconds(SECONDS, slices.Clone(robots))
	for i := range robots {
		if robots[i].px < WIDTH/2 && robots[i].py < HEIGHT/2 {
			quadrant[0]++
		} else if robots[i].px < WIDTH/2 && robots[i].py > HEIGHT/2 {
			quadrant[1]++
		} else if robots[i].px > WIDTH/2 && robots[i].py < HEIGHT/2 {
			quadrant[2]++
		} else if robots[i].px > WIDTH/2 && robots[i].py > HEIGHT/2 {
			quadrant[3]++
		}
	}
	return quadrant[0] * quadrant[1] * quadrant[2] * quadrant[3]
}

func part2(robots []Robot) int {
	var bestX, bestY int
	clonedRobots := slices.Clone(robots)
	smallestVariance := float64(-1)
	for i := range HEIGHT {
		clonedRobots = moveNSeconds(1, clonedRobots)
		v := variance(clonedRobots, false)
		if v < smallestVariance || smallestVariance < 0 {
			smallestVariance = v
			bestY = i + 1
		}
	}
	clonedRobots = slices.Clone(robots)
	smallestVariance = float64(-1)
	for i := range WIDTH {
		clonedRobots = moveNSeconds(1, clonedRobots)
		v := variance(clonedRobots, true)
		if v < smallestVariance || smallestVariance < 0 {
			smallestVariance = v
			bestX = i + 1
		}
	}
	return chineseRemainderTheorem(bestX, bestY, WIDTH, HEIGHT)
}

func chineseRemainderTheorem(a, b, mod1, mod2 int) int {
	// x = a + m*k
	// a + m*k = b (mod n)
	// m*k = b-a (mod n)

	inverse := inverse(mod1, mod2)
	k := ((b-a)*inverse%mod2 + mod2) % mod2
	result := a + mod1*k
	return result % (mod1 * mod2)
}

func inverse(x, m int) int {
	for i := range m {
		if (x*i)%m == 1 {
			return i
		}
	}
	return -1
}

func variance(robots []Robot, row bool) float64 {
	pos := make([]int, len(robots))
	s := 0
	for i, robot := range robots {
		if row {
			pos[i] = robot.px
		} else {
			pos[i] = robot.py
		}
		s += pos[i]
	}
	m := float64(s) / float64(len(pos))
	sd := float64(0)
	for _, n := range pos {
		diff := float64(n) - m
		sd += diff * diff
	}
	return sd / (float64(len(robots) - 1))
}

func moveNSeconds(n int, robots []Robot) []Robot {
	for i := range robots {
		robots[i].px = (robots[i].px + robots[i].vx*n) % WIDTH
		robots[i].py = (robots[i].py + robots[i].vy*n) % HEIGHT
		if robots[i].px < 0 {
			robots[i].px += WIDTH
		}
		if robots[i].py < 0 {
			robots[i].py += HEIGHT
		}
	}
	return robots
}
