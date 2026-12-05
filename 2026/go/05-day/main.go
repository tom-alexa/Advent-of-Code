package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Set[T comparable] map[T]bool

const (
	ADD  = 0 // 00x
	MUL  = 1 // 10x
	DIV  = 2 // 20x
	REP  = 3 // 3yx
	OCT  = 4 // 400
	BKSP = 5 // 500

	DIGIT = 8 // must be even, because of REPLACE that needs two numbers
)

func main() {
	start := time.Now()

	buttons := parse()

	solution1 := part1(buttons)
	solution2 := part2(buttons)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

func parse() (buttons []int) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for b := range strings.FieldsSeq(in) {
		b = strings.Trim(strings.Trim(b, "["), "]")
		if strings.Contains(b, "*") {
			n, _ := strconv.Atoi(b[1:])
			buttons = append(buttons, MUL*(1<<DIGIT)+n)
		} else if strings.Contains(b, "/") {
			n, _ := strconv.Atoi(b[1:])
			buttons = append(buttons, DIV*(1<<DIGIT)+n)
		} else if strings.Contains(b, "->") {
			parts := strings.Split(b, "->")
			n1, _ := strconv.Atoi(parts[0])
			n2, _ := strconv.Atoi(parts[1])
			buttons = append(buttons, REP*(1<<DIGIT)+n2*(1<<(DIGIT/2))+n1)
		} else if b == "oct" {
			buttons = append(buttons, OCT*(1<<DIGIT))
		} else if b == "bksp" {
			buttons = append(buttons, BKSP*(1<<DIGIT))
		} else {
			n, _ := strconv.Atoi(b)
			buttons = append(buttons, n)
		}
	}
	return buttons
}

func part1(buttons []int) int {
	nums := obtainNumbers(0, buttons, make(Set[int]), -1, 3)
	return sum(nums)
}

func part2(buttons []int) int {
	nums := obtainNumbers(0, buttons, make(Set[int]), 4, -1)
	return sum(nums)
}

func obtainNumbers(n int, buttons []int, obtained Set[int], k int, d int) Set[int] {
	if d == 0 || (obtained[n] && d < 0) {
		obtained[n] = true
		return obtained
	}
	obtained[n] = true
	for _, button := range buttons {
		m := pushButton(n, button, k)
		obtained = obtainNumbers(m, buttons, obtained, k, max(-1, d-1))
	}
	return obtained
}

func pushButton(n int, button int, k int) int {
	x := button % (1 << (DIGIT / 2))
	y := button % (1 << DIGIT) / (1 << (DIGIT / 2))
	switch button / (1 << DIGIT) {
	case ADD:
		return add(n, x, k)
	case MUL:
		return mul(n, x, k)
	case DIV:
		return n / x
	case REP:
		return repl(n, x, y)
	case OCT:
		return oct(n, k)
	case BKSP:
		return bksp(n)
	default:
		return -1
	}
}

func add(n int, x int, k int) int {
	xStr := strconv.Itoa(x)
	nStr := strconv.Itoa(n)
	nStr = nStr + xStr
	if k > 0 && len(nStr) > k {
		return n
	}
	n, _ = strconv.Atoi(nStr)
	return n
}

func mul(n int, x int, k int) int {
	if k > 0 && n*x >= pow(10, k) {
		return n
	}
	return n * x
}

func repl(n int, x int, y int) int {
	var builder strings.Builder
	nStr := strconv.Itoa(n)
	xStr := strconv.Itoa(x)
	yStr := strconv.Itoa(y)
	for _, c := range nStr {
		if string(c) == xStr {
			builder.WriteString(yStr)
		} else {
			builder.WriteRune(c)
		}
	}
	n, _ = strconv.Atoi(builder.String())
	return n
}

func oct(n int, k int) int {
	nStr := strconv.FormatInt(int64(n), 8)
	if len(nStr) > k {
		return n
	}
	n, _ = strconv.Atoi(nStr)
	return n
}
func bksp(n int) int {
	nStr := strconv.Itoa(n)
	if len(nStr) <= 1 {
		return 0
	}
	nStr = nStr[:len(nStr)-1]
	n, _ = strconv.Atoi(nStr)
	return n
}

func pow(n int, e int) int {
	result := 1
	for range e {
		result *= n
	}
	return result
}

func sum(nums Set[int]) (total int) {
	for n := range nums {
		total += n
	}
	return total
}
