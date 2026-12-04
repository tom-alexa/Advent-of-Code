package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()

	barcodes := parse()

	solution1 := part1(barcodes)
	solution2 := part2(barcodes)

	elapsed := time.Since(start)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %d\n", solution2)

	fmt.Printf("\nTime: %d ms\n", elapsed.Milliseconds())
}

func parse() (barcodes [][]rune) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		barcodes = append(barcodes, []rune(line))
	}
	return barcodes
}

func part1(barcodes [][]rune) (total int) {
	for _, barcode := range barcodes {
		total += fewestInstructions(barcode)
	}
	return total
}

func part2(barcodes [][]rune) int {
	barcode := merge(barcodes)
	return fewestInstructions(barcode)
}

func fewestInstructions(barcode []rune) int {
	for diff := 1; diff < len(barcode)+1; diff++ {
		valid := true
		for i := range diff {
			if !validate(i, diff, barcode) {
				valid = false
				break
			}
		}
		if valid {
			return diff
		}
	}
	return -1
}

func validate(index, diff int, barcode []rune) bool {
	color := '?'
	for i := index; i < len(barcode); i += diff {
		c := barcode[i]
		if color != '?' && color != c && c != '?' {
			return false
		}
		if color == '?' {
			color = c
		}
	}
	return true
}

func merge(barcodes [][]rune) (newBarcode []rune) {
	for _, barcode := range barcodes {
		newBarcode = append(newBarcode, barcode...)
	}
	return newBarcode
}
