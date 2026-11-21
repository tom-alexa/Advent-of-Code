package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	results, equations := parse()

	solution1 := part1(results, equations)
	solution2 := part2(results, equations)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (results []int, equations [][]int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		f := strings.Split(line, ":")
		result, _ := strconv.Atoi(f[0])
		var equation []int
		for s := range strings.FieldsSeq(strings.TrimSpace(f[1])) {
			n, _ := strconv.Atoi(s)
			equation = append(equation, n)
		}
		results = append(results, result)
		equations = append(equations, equation)
	}
	return results, equations
}

func part1(results []int, equations [][]int) int {
	calibrationResult := 0
	for i := range len(results) {
		if checkEquationPart1(results[i], equations[i], 0, 0) {
			calibrationResult += results[i]
		}
	}
	return calibrationResult
}

func part2(results []int, equations [][]int) int {
	calibrationResult := 0
	for i := range len(results) {
		if checkEquationPart2(results[i], equations[i], 0, 0) {
			calibrationResult += results[i]
		}
	}
	return calibrationResult
}

func checkEquationPart1(result int, equation []int, index int, current int) bool {
	if index >= len(equation) {
		return current == result
	}
	if current > result {
		return false
	}
	if checkEquationPart1(result, equation, index+1, current+equation[index]) {
		return true
	}
	if checkEquationPart1(result, equation, index+1, current*equation[index]) {
		return true
	}
	return false
}

func checkEquationPart2(result int, equation []int, index int, current int) bool {
	if index >= len(equation) {
		return current == result
	}
	if current > result {
		return false
	}
	if checkEquationPart2(result, equation, index+1, current+equation[index]) {
		return true
	}
	if checkEquationPart2(result, equation, index+1, current*equation[index]) {
		return true
	}
	if index >= 1 {
		current = concatenate(current, equation[index])
		if checkEquationPart2(result, equation, index+1, current) {
			return true
		}
	}
	return false
}

func concatenate(x, y int) int {
	n, _ := strconv.Atoi(strconv.Itoa(x) + strconv.Itoa(y))
	return n
}
