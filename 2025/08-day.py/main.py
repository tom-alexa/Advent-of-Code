from math import sqrt


def get_input() -> list[tuple[int, int, int]]:
    positions = []
    with open("input.txt", "r") as f:
        for line in f.readlines():
            positions.append(tuple(map(int, line.strip().split(","))))
    return positions


def calculate_euclidean_distance(
    c1: int, c2: int, positions: list[tuple[int, int, int]]
) -> float:
    return sqrt(
        abs(positions[c1][0] - positions[c2][0]) ** 2
        + abs(positions[c1][1] - positions[c2][1]) ** 2
        + abs(positions[c1][2] - positions[c2][2]) ** 2
    )


def calculate_distances(
    positions: list[tuple[int, int, int]]
) -> list[tuple[tuple[int, int], float]]:
    distances = []
    for i in range(len(positions)):
        for j in range(i + 1, len(positions)):
            distances.append(((i, j), calculate_euclidean_distance(i, j, positions)))
    distances.sort(key=lambda x: x[1], reverse=True)
    return distances


def merge_closest(
    distances: list[tuple[tuple[int, int], float]],
    circuits_indexes: list[int],
    circuits: dict[int, set[int]],
) -> tuple[int, int]:
    (i, j), _ = distances.pop()
    ci = circuits_indexes[i]
    cj = circuits_indexes[j]
    if ci == cj:
        return -1, -1
    circuits[ci] = circuits[ci].union(circuits[cj])
    for c in circuits[cj]:
        circuits_indexes[c] = ci
    circuits[cj] = set()
    return i, j


def compute_part_1(positions: list[tuple[int, int, int]]) -> int:
    distances = calculate_distances(positions)
    circuits = {i: {i} for i in range(len(positions))}
    circuits_indexes = [i for i in range(len(positions))]
    for _ in range(1000):
        merge_closest(distances, circuits_indexes, circuits)
    sorted_circuits = sorted(
        list(circuits.values()), key=lambda x: len(x), reverse=True
    )
    total = 1
    for i in range(3):
        total *= len(sorted_circuits[i])
    return total


def compute_part_2(positions: list[tuple[int, int, int]]) -> int:
    distances = calculate_distances(positions)
    circuits = {i: {i} for i in range(len(positions))}
    circuits_indexes = [i for i in range(len(positions))]
    while True:
        i, j = merge_closest(distances, circuits_indexes, circuits)
        if len(circuits[circuits_indexes[i]]) == len(positions):
            return positions[i][0] * positions[j][0]


def main() -> None:
    positions: list[tuple[int, int, int]] = get_input()
    solution_1 = compute_part_1(positions)
    solution_2 = compute_part_2(positions)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
