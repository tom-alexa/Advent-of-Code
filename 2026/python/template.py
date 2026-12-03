from time import perf_counter


def main() -> None:
    start = perf_counter()

    inp = parse()  # TODO: Change number of variables

    solution1 = part1(inp)
    solution2 = part2(inp)

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    t = perf_counter() - start

    print(f"\nTime: {t*1000:.3f} ms")


def parse() -> list[int]:  # TODO: Change output values
    inp = []
    with open("input.txt") as f:
        for l in f.readlines():
            inp.append(int(l.strip()))
    return inp


def part1(inp: list[int]) -> int:  # TODO: Change input values
    return 1


def part2(inp: list[int]) -> int:  # TODO: Change input values
    return 2


if __name__ == "__main__":
    main()
