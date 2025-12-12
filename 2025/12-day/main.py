def get_input() -> tuple[list[list[str]], list[tuple[tuple[int, int], list[int]]]]:
    presents = []
    grids = []
    with open("input.txt", "r") as f:
        input = f.read().split("\n\n")
        for s in input[:-1]:
            presents.append(s.strip().split("\n")[1:])
        for s in input[-1].strip().split("\n"):
            size, pr = s.strip().split(": ")
            size_int = tuple(map(int, size.split("x")))
            pres = list(map(int, pr.split(" ")))
            grids.append((size_int, pres))
    print(presents)
    return presents, grids


def compute_part_1(presents, grids) -> int:
    total = 0
    presents_count = []
    for p in presents:
        presents_count.append(p[0].count("#") + p[1].count("#") + p[2].count("#"))
    for size, prs in grids:
        minimum = 0
        for i, pr in enumerate(prs):
            minimum += pr * presents_count[i]
        if size[0] * size[1] >= minimum:
            total += 1
    return total


def main() -> None:
    presents, grids = get_input()
    solution_1 = compute_part_1(presents, grids)
    print(f"Part 01: {solution_1}")


if __name__ == "__main__":
    main()
