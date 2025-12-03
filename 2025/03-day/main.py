def get_input() -> list[list[int]]:
    banks = []
    with open("input.txt", "r") as f:
        for l in f.readlines():
            l = l.strip()
            banks.append(list(map(int, list(l))))
    return banks


def calculate_solution(biggests: list[int]) -> int:
    solution = ""
    for n in biggests:
        solution += str(n)
    return int(solution)


def calculate_biggests(n: int, i: int, b_size: int, biggests: list[int]) -> None:
    for j, j_num in enumerate(biggests):
        if n > j_num and j <= i < b_size - (len(biggests) - j - 1):
            biggests[j] = n
            for k in range(j + 1, len(biggests)):
                biggests[k] = 0
            break


def compute_part_1(banks: list[list[int]]) -> int:
    solution = 0
    for bank in banks:
        biggests = [0] * 2
        for i, n in enumerate(bank):
            calculate_biggests(n, i, len(bank), biggests)
        solution += calculate_solution(biggests)
    return solution


def compute_part_2(banks: list[list[int]]) -> int:
    solution = 0
    for bank in banks:
        biggests = [0] * 12
        for i, n in enumerate(bank):
            calculate_biggests(n, i, len(bank), biggests)
        solution += calculate_solution(biggests)
    return solution


def main() -> None:
    banks = get_input()
    solution_1 = compute_part_1(banks)
    solution_2 = compute_part_2(banks)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
