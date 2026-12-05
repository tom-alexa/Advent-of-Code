package main

func part1DFS(buttons []int) int {
	nums := obtainNumbersDFS(0, buttons, make(Set[int]), -1, 3)
	return sum(nums)
}

func part2DFS(buttons []int) int {
	nums := obtainNumbersDFS(0, buttons, make(Set[int]), 4, -1)
	return sum(nums)
}

func obtainNumbersDFS(n int, buttons []int, obtained Set[int], k int, d int) Set[int] {
	if d == 0 || (obtained[n] && d < 0) {
		obtained[n] = true
		return obtained
	}
	obtained[n] = true
	for _, button := range buttons {
		m := pushButton(n, button, k)
		obtained = obtainNumbersDFS(m, buttons, obtained, k, max(-1, d-1))
	}
	return obtained
}
