from time import perf_counter
from collections import deque

# shift for Button type
# must be even, because REPLACE needs two numbers
# minimum 8; two numbers, each 10 values -> 4 bits
DIGIT = 8


class Button:
    ADD = 0  # 00x
    MUL = 1  # 10x
    DIV = 2  # 20x
    REP = 3  # 3yx
    OCT = 4  # 400
    BKSP = 5  # 500


def main() -> None:
    start = perf_counter()

    buttons = parse()

    solution1 = part1(buttons)
    solution2 = part2(buttons)

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    t = perf_counter() - start

    print(f"\nTime: {t*1000:.3f} ms")


def parse() -> list[int]:
    buttons = []
    with open("input.txt") as f:
        for b in f.read().split():
            b = b.strip("[]")
            if "*" in b:
                n = int(b[1:])
                buttons.append(Button.MUL * (1 << DIGIT) + n)
            elif "/" in b:
                n = int(b[1:])
                buttons.append(Button.DIV * (1 << DIGIT) + n)
            elif "->" in b:
                n1, n2 = map(int, b.split("->"))
                buttons.append(
                    Button.REP * (1 << DIGIT) + n2 * (1 << (DIGIT // 2)) + n1
                )
            elif b == "oct":
                buttons.append(Button.OCT * (1 << DIGIT))
            elif b == "bksp":
                buttons.append(Button.BKSP * (1 << DIGIT))
            else:
                buttons.append(int(b))
    return buttons


def part1(buttons: list[int]) -> int:
    nums = obtainNumbers(-1, 3, buttons)
    return sum(nums)


def part2(buttons: list[int]) -> int:
    nums = obtainNumbers(4, -1, buttons)
    return sum(nums)


def obtainNumbers(k: int, depth: int, buttons: list[int]) -> set[int]:
    start = (int(0), depth)
    obtained = set()
    q = deque()
    q.append(start)
    in_queue = set([start])
    while q:
        item = q.popleft()
        in_queue.remove(item)
        obtained.add(item)
        n, d = item
        if d == 0:
            continue
        for button in buttons:
            m = pushButton(n, button, k)
            new_d = max(-1, d - 1)
            new_item = (m, new_d)
            if new_item in obtained or new_item in in_queue:
                continue
            q.append(new_item)
            in_queue.add(new_item)

    return {item[0] for item in obtained}


def pushButton(n: int, button: int, k: int) -> int:
    x = button % (1 << (DIGIT // 2))
    y = button % (1 << DIGIT) // (1 << (DIGIT // 2))
    match button // (1 << DIGIT):
        case Button.ADD:
            return add(n, x, k)
        case Button.MUL:
            return mul(n, x, k)
        case Button.DIV:
            return n // x
        case Button.REP:
            return int(str(n).replace(str(x), str(y)))
        case Button.OCT:
            return octal(n, k)
        case Button.BKSP:
            return bksp(n)
        case _:
            return -1


def add(n: int, x: int, k: int) -> int:
    nStr = str(n) + str(x)
    if k > 0 and len(nStr) > k:
        return n
    return int(nStr)


def mul(n: int, x: int, k: int) -> int:
    if k > 0 and n * x >= 10**k:
        return n
    return n * x


def octal(n: int, k: int) -> int:
    m = oct(n)[2:]
    if k > 0 and len(str(m)) > k:
        return n
    return int(m)


def bksp(n: int) -> int:
    nStr = str(n)
    if len(nStr) <= 1:
        return 0
    return int(nStr[:-1])


if __name__ == "__main__":
    main()
