from time import perf_counter


def main():
    start = perf_counter()

    grid = parse()

    solution1 = part1(grid)
    solution2 = part2(grid)

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    t = perf_counter() - start

    print(f"\nTime: {t*1000:.3f} ms")


def parse() -> list[list[bool]]:
    grid = []
    with open("input.txt") as f:
        for l in f.readlines():
            row = []
            for c in l:
                if c == "#":
                    row.append(True)
                else:
                    row.append(False)
            grid.append(row)
    return grid


def part1(grid: list[list[bool]]) -> int:
    total = 0
    for i in range(len(grid) - 1):
        for j in range(len(grid[i]) - 1):
            for k in range(1, len(grid) - i):
                if j + k >= len(grid[i]):
                    break
                if (
                    grid[i][j]
                    and grid[i + k][j]
                    and grid[i][j + k]
                    and grid[i + k][j + k]
                ):
                    total += 1
    return total


def part2(grid: list[list[bool]]) -> int:
    total = 0
    for i in range(len(grid) - 1):
        for j in range(len(grid[i]) - 1):
            if not tree(i, j, grid):
                continue
            for k in range(i + 1, len(grid)):
                for l in range(j + 1):
                    d1 = k - i
                    d2 = j - l
                    if (
                        tree(k, l, grid)
                        and tree(k + d2, l + d1, grid)
                        and tree(i + d2, j + d1, grid)
                    ):
                        total += 1
    return total


def tree(i, j: int, grid: list[list[bool]]) -> bool:
    if i >= len(grid) or j >= len(grid[i]):
        return False
    return grid[i][j]


if __name__ == "__main__":
    main()
