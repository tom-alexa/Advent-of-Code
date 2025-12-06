def get_input_1() -> list[tuple[bool, list[int]]]:
    problems = []
    numbers = []
    with open("input.txt") as f:
        for i, l in enumerate(f.readlines()):
            if l[0] in "*+":
                addings = [a == "+" for a in l.strip().split()]
                problems.extend(zip(addings, numbers))
                continue
            n = list(map(int, l.strip().split()))
            for j, c in enumerate(n):
                if i == 0:
                    numbers.append([c])
                    continue
                numbers[j].append(c)
    return problems


def get_input_2() -> list[tuple[bool, list[int]]]:
    p = get_input_1()
    problems = []
    numbers = []
    addings = []
    with open("input.txt") as f:
        lines = f.readlines()
        for i, c in enumerate(lines[-1]):
            if i == 0:
                continue
            if c != " ":
                size = i - 1
                break
        for i, l in enumerate(lines):
            if l[0] in "*+":
                addings = [a == "+" for a in l.strip().split()]
                continue
            cols = len(list(map(int, l.strip().split())))
            if i == 0:
                for j in range(cols):
                    numbers.append([])
                    size = 0
                    for nn in p[j][1]:
                        if len(str(nn)) > size:
                            size = len(str(nn))
                    for _ in range(size):
                        numbers[-1].append([])
            done = 0
            for col in range(cols):
                size = 0
                for nn in p[col][1]:
                    if len(str(nn)) > size:
                        size = len(str(nn))
                for index in range(size):
                    numbers[col][index] += l[done + index]
                done += size + 1
    for i, col in enumerate(numbers):
        new_nums = []
        for nums in col:
            new_nums.append(int("".join(nums)))
        problems.append((addings[i], new_nums))
    return problems


def compute_solution(problems: list[tuple[bool, list[int]]]):
    solution = 0
    for adding, numbers in problems:
        if adding:
            solution += sum(numbers)
            continue
        tmp = 1
        for n in numbers:
            tmp *= n
        solution += tmp
    return solution


def main() -> None:
    problems = get_input_1()
    solution_1 = compute_solution(problems)
    problems = get_input_2()
    solution_2 = compute_solution(problems)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
