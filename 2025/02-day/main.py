def get_ranges() -> list[list[int]]:
    ranges = []
    with open("input.txt", "r") as f:
        ranges_string = f.readline().split(",")
        for r in ranges_string:
            ranges.append(list(map(int, r.split("-"))))
    return ranges


def compute_part_1(ranges: list[list[int]]) -> int:
    solution = 0
    for m_range in ranges:
        for n in range(m_range[0], m_range[1] + 1):
            n_str = str(n)
            n_len = len(n_str)
            if n_len % 2 != 0:
                continue
            n_half_len = n_len // 2
            if n_str[:n_half_len] != n_str[n_half_len:]:
                continue
            solution += n
    return solution


def compute_part_2(ranges: list[list[int]]) -> int:
    solution = 0
    for m_range in ranges:
        for n in range(m_range[0], m_range[1] + 1):
            n_str = str(n)
            n_len = len(n_str)
            for i in range(1, n_len // 2 + 1):
                valid = False
                if n_len % i != 0:
                    continue
                for j in range(n_len // i):
                    if n_str[:i] != n_str[i * j : i * (j + 1)]:
                        valid = True
                        break
                if valid:
                    continue
                solution += n
                break
    return solution


def main() -> None:
    ranges = get_ranges()
    solution_1 = compute_part_1(ranges)
    solution_2 = compute_part_2(ranges)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
