from collections import Counter
from time import perf_counter


def main():
    start = perf_counter()

    ids = parse()

    counter = Counter(ids).most_common()
    solution1 = part1(counter)
    solution2 = part2(counter)

    t = perf_counter() - start

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    print(f"\nTime: {t*1000:.3f} ms")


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
