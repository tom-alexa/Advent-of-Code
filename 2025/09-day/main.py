def get_input() -> list[tuple[int, int]]:
    positions = []
    with open("input.txt") as f:
        for row in f.readlines():
            positions.append(tuple(map(int, row.strip().split(","))))
    return positions


def previous(i: int, positions: list[tuple[int, int]]) -> tuple[int, int]:
    return positions[-1] if i - 1 < 0 else positions[i - 1]


def nextp(i: int, positions: list[tuple[int, int]]) -> tuple[int, int]:
    return positions[0] if i + 1 >= len(positions) else positions[i + 1]


def compute_part_1(positions: list[tuple[int, int]]) -> int:
    biggest = 0
    for i, a in enumerate(positions):
        for b in positions[i + 1 :]:
            biggest = max(biggest, (abs(a[0] - b[0]) + 1) * (abs(a[1] - b[1]) + 1))
    return biggest


def compute_part_2(positions: list[tuple[int, int]]) -> int:
    biggest = 0
    for i, a in enumerate(positions):
        for b in positions[i + 1 :]:
            valid = True
            for k, c in enumerate(positions):
                c_next = nextp(k, positions)
                c_prev = previous(k, positions)
                if min(a[0], b[0]) < c[0] < max(a[0], b[0]):
                    if (
                        min(a[1], b[1]) < c[1] < max(a[1], b[1])
                        and c[0] != a[0]
                        and c[0] != b[0]
                    ):
                        valid = False
                        break
                    if a[1] == b[1] == c[1]:
                        continue
                    if c[1] >= max(a[1], b[1]):
                        if c_next[1] < max(a[1], b[1]) or c_prev[1] < max(a[1], b[1]):
                            valid = False
                            break
                    if c[1] <= min(a[1], b[1]):
                        if c_next[1] > min(a[1], b[1]) or c_prev[1] > min(a[1], b[1]):
                            valid = False
                            break
                if min(a[1], b[1]) < c[1] < max(a[1], b[1]):
                    if (
                        min(a[0], b[0]) < c[0] < max(a[0], b[0])
                        and c[1] != a[1]
                        and c[1] != b[1]
                    ):
                        valid = False
                        break
                    if a[0] == b[0] == c[0]:
                        continue
                    if c[0] >= max(a[0], b[0]):
                        if c_next[0] < max(a[0], b[0]) or c_prev[0] < max(a[0], b[0]):
                            valid = False
                            break
                    if c[0] <= min(a[0], b[0]):
                        if c_next[0] > min(a[0], b[0]) or c_prev[0] > min(a[0], b[0]):
                            valid = False
                            break
            if valid:
                biggest = max(biggest, (abs(a[0] - b[0]) + 1) * (abs(a[1] - b[1]) + 1))
    return biggest


def main() -> None:
    positions = get_input()
    solution_1 = compute_part_1(positions)
    solution_2 = compute_part_2(positions)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
