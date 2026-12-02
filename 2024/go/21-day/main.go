package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Positions struct {
	pos, newPos, invalid [2]int
}

type State struct {
	code  string
	depth int
}

func main() {
	codes := parse()

	solution1 := solve(codes, 3)
	solution2 := solve(codes, 26)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)
}

func parse() (codes []string) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		codes = append(codes, line)
	}
	return codes
}

func solve(codes []string, n int) (complexities int) {
	for _, code := range codes {
		movement := getMovement(code, n, true, make(map[State]int))
		n, _ := strconv.Atoi(code[:len(code)-1])
		complexities += n * movement
	}
	return complexities
}

func getMovement(code string, n int, numeric bool, memo map[State]int) int {
	if n == 0 {
		return len(code)
	}
	v, ok := memo[State{code: code, depth: n}]
	if ok {
		return v
	}
	var pos, newPos, invalid [2]int
	if numeric {
		pos = numbericKeypad('A')
		invalid = numbericKeypad('-')
	} else {
		pos = directionalKeypad('A')
		invalid = directionalKeypad('-')
	}
	saved := make(map[Positions][]string)
	total := 0
	for _, c := range code {
		best := -1
		if numeric {
			newPos = numbericKeypad(c)
		} else {
			newPos = directionalKeypad(c)
		}
		sequences := findSequences(pos, newPos, invalid, saved)
		for _, s := range sequences {
			l := getMovement(s+"A", n-1, false, memo)
			if best < 0 || l < best {
				best = l
			}
		}
		total += best
		pos = newPos
	}
	memo[State{code: code, depth: n}] = total
	return total
}

func findSequences(pos, newPos, invalid [2]int, saved map[Positions][]string) (sequences []string) {
	if pos == newPos {
		return []string{""}
	}
	p := Positions{pos: pos, newPos: newPos, invalid: invalid}
	v, ok := saved[p]
	if ok {
		return v
	}
	if newPos[0] < pos[0] {
		nextPos := [2]int{pos[0] - 1, pos[1]}
		if nextPos != invalid {
			seq := findSequences(nextPos, newPos, invalid, saved)
			for _, s := range seq {
				sequences = append(sequences, string('v')+s)
			}
		}
	}
	if newPos[0] > pos[0] {
		nextPos := [2]int{pos[0] + 1, pos[1]}
		if nextPos != invalid {
			seq := findSequences(nextPos, newPos, invalid, saved)
			for _, s := range seq {
				sequences = append(sequences, string('^')+s)
			}
		}
	}
	if newPos[1] < pos[1] {
		nextPos := [2]int{pos[0], pos[1] - 1}
		if nextPos != invalid {
			seq := findSequences(nextPos, newPos, invalid, saved)
			for _, s := range seq {
				sequences = append(sequences, string('<')+s)
			}
		}
	}
	if newPos[1] > pos[1] {
		nextPos := [2]int{pos[0], pos[1] + 1}
		if nextPos != invalid {
			seq := findSequences(nextPos, newPos, invalid, saved)
			for _, s := range seq {
				sequences = append(sequences, string('>')+s)
			}
		}
	}
	saved[p] = sequences
	return sequences
}

func numbericKeypad(c rune) [2]int {
	switch c {
	case 'A':
		return [2]int{0, 2}
	case '0':
		return [2]int{0, 1}
	default:
		n, e := strconv.Atoi(string(c))
		if e == nil {
			m := n + 2
			return [2]int{m / 3, m % 3}
		}
	}
	return [2]int{0, 0}
}

func directionalKeypad(c rune) [2]int {
	switch c {
	case 'A':
		return [2]int{1, 2}
	case '^':
		return [2]int{1, 1}
	case '<':
		return [2]int{0, 0}
	case 'v':
		return [2]int{0, 1}
	case '>':
		return [2]int{0, 2}
	default:
		return [2]int{1, 0}
	}
}
