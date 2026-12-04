from time import perf_counter


def main() -> None:
    start = perf_counter()

    barcodes = parse()

    solution1 = part1(barcodes)
    solution2 = part2(barcodes)

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    t = perf_counter() - start

    print(f"\nTime: {t*1000:.0f} ms")


def parse() -> list[str]:
    barcodes = []
    with open("input.txt") as f:
        return [l.strip() for l in f]


def part1(barcodes: list[str]) -> int:
    total = 0
    for barcode in barcodes:
        total += fewest_instructions(barcode)
    return total


def part2(barcodes: list[str]) -> int:
    barcode = merge(barcodes)
    return fewest_instructions(barcode)


def fewest_instructions(barcode: str) -> int:
    for diff in range(1, len(barcode) + 1):
        valid = True
        for i in range(diff):
            if not validate(i, diff, barcode):
                valid = False
                break
        if valid:
            return diff
    return -1


def validate(index: int, diff: int, barcode: str) -> bool:
    color = "?"
    for i in range(index, len(barcode), diff):
        c = barcode[i]
        if color != "?" and color != c and c != "?":
            return False
        if color == "?":
            color = c
    return True


def merge(barcodes: list[str]) -> str:
    return "".join(barcodes)


if __name__ == "__main__":
    main()
