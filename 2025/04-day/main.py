from copy import deepcopy


def get_input() -> list[list[str]]:
    with open("input.txt") as f:
        diagram = list(map(list, map(str.strip, f.readlines())))
    return diagram


def compute_part_1(diagram: list[list[str]]) -> int:
    n_positions = 0
    for i, line in enumerate(diagram):
        for j, roll in enumerate(line):
            if roll != "@":
                continue
            n_adjacent_rolls = 0
            for k in range(i - 1, i + 2):
                for m in range(j - 1, j + 2):
                    if k == i and m == j:
                        continue
                    if k < 0 or k >= len(diagram) or m < 0 or m >= len(line):
                        continue
                    if diagram[k][m] == "@":
                        n_adjacent_rolls += 1
            if n_adjacent_rolls < 4:
                n_positions += 1
    return n_positions


def compute_part_2(diagram: list[list[str]]) -> int:
    n_positions = 0
    removed = set()
    for i, line in enumerate(diagram):
        for j, roll in enumerate(line):
            if roll != "@":
                continue
            n_adjacent_rolls = 0
            for k in range(i - 1, i + 2):
                for m in range(j - 1, j + 2):
                    if k == i and m == j:
                        continue
                    if k < 0 or k >= len(diagram) or m < 0 or m >= len(line):
                        continue
                    if diagram[k][m] == "@":
                        n_adjacent_rolls += 1
            if n_adjacent_rolls < 4:
                n_positions += 1
                removed.add((i, j))
                diagram[i][j] = "."
    while removed:
        old_removed = set(deepcopy(removed))
        removed = set()
        was_new = set()
        for ii, jj in old_removed:
            for i in range(ii - 1, ii + 2):
                for j in range(jj - 1, jj + 2):
                    if ii == i and jj == j:
                        continue
                    if i < 0 or i >= len(diagram) or j < 0 or j >= len(diagram[i]):
                        continue
                    if (i, j) in was_new:
                        continue
                    roll = diagram[i][j]
                    if roll != "@":
                        continue
                    n_adjacent_rolls = 0
                    for k in range(i - 1, i + 2):
                        for m in range(j - 1, j + 2):
                            if k == i and m == j:
                                continue
                            if (
                                k < 0
                                or k >= len(diagram)
                                or m < 0
                                or m >= len(diagram[i])
                            ):
                                continue
                            if diagram[k][m] == "@":
                                n_adjacent_rolls += 1
                    if n_adjacent_rolls < 4:
                        n_positions += 1
                        removed.add((i, j))
                        diagram[i][j] = "."
                        was_new.add((i, j))
        old_removed = removed
    return n_positions


def main() -> None:
    diagram = get_input()
    solution_1 = compute_part_1(diagram)
    solution_2 = compute_part_2(diagram)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
