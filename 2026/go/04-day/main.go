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
		var barcode []rune
		for _, c := range line {
			barcode = append(barcode, c)
		}
		barcodes = append(barcodes, barcode)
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
	validation := make([]bool, len(barcode)+1)
	for i := 1; i < len(validation); i++ {
		validation[i] = true
	}
	for i := range barcode {
		for j, v := range validation {
			if !v {
				continue
			}
			if !validate(i, j, barcode) {
				validation[j] = false
			}
		}
	}
	return smallestTrue(validation)
}

func validate(index, diff int, barcode []rune) bool {
	if c := barcode[index]; c != '?' {
		return validateFor(c, index+diff, diff, barcode)
	}
	for _, c := range []rune{'r', 'o', 'y', 'g', 'b', 'v'} {
		if validateFor(c, index+diff, diff, barcode) {
			return true
		}
	}
	return false
}

func validateFor(c rune, index, diff int, barcode []rune) bool {
	for i := index; i < len(barcode); i += diff {
		if barcode[i] != c && barcode[i] != '?' {
			return false
		}
	}
	return true
}

func smallestTrue(array []bool) int {
	for i, a := range array {
		if a {
			return i
		}
	}
	return -1
}

func merge(barcodes [][]rune) (newBarcode []rune) {
	for _, barcode := range barcodes {
		newBarcode = append(newBarcode, barcode...)
	}
	return newBarcode
}
