package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type Set[T comparable] map[T]bool

func main() {
	pairs := parse()

	connections := getConnections(pairs)

	solution1 := part1(connections)
	solution2 := part2(connections)

	fmt.Printf("Part 1: %d\n", solution1)
	fmt.Printf("Part 2: %s\n", solution2)
}

func parse() (pairs [][2]string) {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	in := strings.TrimSpace(string(raw))
	for line := range strings.SplitSeq(in, "\n") {
		computers := strings.Split(line, "-")
		pairs = append(pairs, [2]string(computers))
	}
	return pairs
}

func part1(connections map[string]Set[string]) int {
	computers := getComputers(connections)
	setsOfThreeComputers := make(Set[[3]string])
	for computer := range computers {
		if computer[0] != 't' {
			continue
		}
		for connected1 := range connections[computer] {
			for connected2 := range connections[computer] {
				if connected1 == connected2 || !connections[connected1][connected2] {
					continue
				}
				set := []string{computer, connected1, connected2}
				sort.Strings(set)
				setsOfThreeComputers[[3]string(set)] = true
			}
		}
	}
	return len(setsOfThreeComputers)
}

func part2(connections map[string]Set[string]) string {
	R, P, X := make(Set[string]), getComputers(connections), make(Set[string])
	clique, _ := findBiggestClique(R, P, X, connections)
	key, _ := getRandomKey(clique)
	return key
}

func findBiggestClique(R, P, X Set[string], connections map[string]Set[string]) (Set[string], int) {
	biggestClique := make(Set[string])
	best := 0
	if len(P) == 0 && len(X) == 0 {
		biggestClique[createUniqueName(R)] = true
		return biggestClique, len(R)
	}
	for len(P) > 0 {
		neighbour, _ := getRandomKey(P)
		newR := copySet(R)
		newR[neighbour] = true
		newP := intersection(P, connections[neighbour])
		newX := intersection(X, connections[neighbour])
		clique, size := findBiggestClique(newR, newP, newX, connections)
		if size > best {
			biggestClique = clique
			best = size
		} else if size == best {
			biggestClique = union(biggestClique, clique)
		}
		delete(P, neighbour)
		X[neighbour] = true
	}
	return biggestClique, best
}

func createUniqueName(computers Set[string]) string {
	var names []string
	for comp := range computers {
		names = append(names, comp)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

func getComputers(connections map[string]Set[string]) Set[string] {
	computers := make(Set[string])
	for c := range connections {
		computers[c] = true
	}
	return computers
}

func getConnections(pairs [][2]string) map[string]Set[string] {
	connections := make(map[string]Set[string])
	for _, pair := range pairs {
		_, ok := connections[pair[0]]
		if !ok {
			connections[pair[0]] = make(Set[string])
		}
		_, ok = connections[pair[1]]
		if !ok {
			connections[pair[1]] = make(Set[string])
		}
		connections[pair[0]][pair[1]] = true
		connections[pair[1]][pair[0]] = true
	}
	return connections
}

func copySet(A Set[string]) Set[string] {
	B := make(Set[string])
	for a := range A {
		B[a] = true
	}
	return B
}

func union(A, B Set[string]) Set[string] {
	C := make(Set[string])
	for a := range A {
		C[a] = true
	}
	for b := range B {
		C[b] = true
	}
	return C
}

func intersection(A, B Set[string]) Set[string] {
	C := make(Set[string])
	for a := range A {
		if B[a] {
			C[a] = true
		}
	}
	return C
}

func getRandomKey(A Set[string]) (string, bool) {
	for a := range A {
		return a, true
	}
	return "", false
}
