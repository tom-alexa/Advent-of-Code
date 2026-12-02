from collections import Counter
from time import perf_counter


def main():
    start = perf_counter()

    program = parse()

    waypoints = createWaypoints()
    solution1 = part1(program, waypoints)
    solution2 = part2(program, waypoints)

    t = perf_counter() - start

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    print(f"\nTime: {t*1000:.3f} ms")


def parse() -> str:
    program = []
    with open("input.txt") as f:
        return f.read().strip()


def part1(program: str, waypoints: dict[str, int]) -> int:
    cur = 0
    for c in program:
        nex = waypoints[c]
        index = cur % 6
        if nex <= index:
            nex += 6
        cur += nex - index
    return cur


def part2(program: str, waypoints: dict[str, int]) -> int:
    counter = Counter(program)
    cur = 0
    while len(counter) > 0:
        best = -1
        waypoint = ""
        for c in counter:
            if counter[c] == 0:
                continue
            nex = waypoints[c]
            index = cur % 6
            if nex <= cur % 6:
                nex += 6
            d = nex - index
            if best < 0 or d > best:
                best = d
                waypoint = c
        cur += best + 6 * counter[waypoint] - 1
        del counter[waypoint]
    return cur


def createWaypoints() -> dict[str, int]:
    w = {}
    points = "roygbv"
    for i in range(len(points)):
        w[points[i]] = i

    return w


if __name__ == "__main__":
    main()
