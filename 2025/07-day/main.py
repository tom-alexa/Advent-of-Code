def get_input() -> tuple[int, list[list[str]]]:
    start = -1
    diagram = []
    with open("input.txt", "r") as f:
        for row in f.readlines():
            diagram.append(list(row.strip()))
            if start == -1 and "S" in row:
                start = row.find("S")

    return start, diagram


def compute_solution_1(start: int, diagram: list[list[str]]) -> int:
    splits = 0
    last = {start}
    size = len(diagram[0])
    for row in diagram[1:]:
        new_last = set()
        for beam in last:
            if row[beam] == ".":
                new_last.add(beam)
                continue
            splits += 1
            if beam - 1 >= 0:
                new_last.add(beam - 1)
            if beam + 1 < size:
                new_last.add(beam + 1)
        last = new_last
    return splits


def count_splits(
    start: int,
    row: int,
    diagram: list[list[str]],
    saved: dict[tuple[int, int], int],
) -> int:
    if row + 1 >= len(diagram):
        return 1
    if (start, row) in saved:
        return saved[(start, row)]
    if diagram[row + 1][start] == ".":
        saved[(start, row)] = count_splits(start, row + 1, diagram, saved)
        return saved[(start, row)]
    saved[(start, row)] = 0
    if start - 1 >= 0:
        saved[(start, row)] += count_splits(start - 1, row + 1, diagram, saved)
    if start + 1 < len(diagram[row]):
        saved[(start, row)] += count_splits(start + 1, row + 1, diagram, saved)
    return saved[(start, row)]


def compute_solution_2(start: int, diagram: list[list[str]]) -> int:
    return count_splits(start, 0, diagram, {})


def main() -> None:
    start, diagram = get_input()
    solution_1 = compute_solution_1(start, diagram)
    solution_2 = compute_solution_2(start, diagram)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
