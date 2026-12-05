package main

func part1BFS(buttons []int) int {
	nums := obtainNumbersBFS(-1, 3, buttons)
	return sum(createSet(nums))
}

func part2BFS(buttons []int) int {
	nums := obtainNumbersBFS(4, -1, buttons)
	return sum(createSet(nums))
}

func obtainNumbersBFS(k int, depth int, buttons []int) Set[[2]int] {
	start := [2]int{0, depth}
	obtained := make(Set[[2]int])
	var q [][2]int
	q = append(q, start)
	obtained[start] = true
	for len(q) > 0 {
		item := q[0]
		q = q[1:]
		n := item[0]
		d := item[1]
		if d == 0 {
			continue
		}
		for _, button := range buttons {
			m := pushButton(n, button, k)
			newD := max(-1, d-1)
			newItem := [2]int{m, newD}
			if obtained[newItem] {
				continue
			}
			q = append(q, newItem)
			obtained[newItem] = true
		}
	}
	return obtained
}
