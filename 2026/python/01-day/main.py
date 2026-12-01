from collections import Counter


def main():
    ids = parse()

    counter = Counter(ids).most_common()
    solution1 = part1(counter)
    solution2 = part2(counter)

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")


def parse() -> list[int]:
    ids = []
    with open("input.txt") as f:
        for l in f.readlines():
            ids.append(int(l.strip()))
    return ids


def part1(counter: list[tuple[int, int]]) -> int:
    return counter[0][0] * counter[1][0] * counter[2][0]


def part2(counter: list[tuple[int, int]]) -> int:
    return counter[-1][0] * counter[-2][0] * counter[-3][0]


if __name__ == "__main__":
    main()
