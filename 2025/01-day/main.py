def main():
    zero = 0
    went_through = 0
    with open("input.txt", "r") as f:
        dial = 50
        for line in f.readlines():
            d = line[0]
            r = int(line[1:])
            if dial == 0 and d == "L":
                went_through -= 1
            dial += r if d == "R" else -r
            went_through += abs(dial // 100)
            dial %= 100
            if dial == 0:
                zero += 1
                if d == "L":
                    went_through += 1
    print(f"Part 01: {zero}")
    print(f"Part 02: {went_through}")


if __name__ == "__main__":
    main()
