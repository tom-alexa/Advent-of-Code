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
    validation = [False] + [True] * len(barcode)
    for i in range(len(barcode)):
        for j in range(len(validation)):
            if not validation[j]:
                continue
            if not validate(i, j, barcode):
                validation[j] = False
    return smallest_true(validation)


def validate(index: int, diff: int, barcode: str) -> bool:
    if barcode[index] != "?":
        return validate_for(barcode[index], index + diff, diff, barcode)
    for c in ["r", "o", "y", "g", "b", "v"]:
        if validate_for(c, index + diff, diff, barcode):
            return True
    return False


def validate_for(c: str, index: int, diff: int, barcode: str) -> bool:
    for i in range(index, len(barcode), diff):
        if barcode[i] != c and barcode[i] != "?":
            return False
    return True


def smallest_true(array: list[bool]) -> int:
    for i in range(len(array)):
        if array[i]:
            return i
    return -1


def merge(barcodes: list[str]) -> str:
    return "".join(barcodes)


if __name__ == "__main__":
    main()
