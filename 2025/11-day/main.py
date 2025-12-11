def get_input() -> dict[str, list[str]]:
    devices = {}
    with open("input.txt", "r") as f:
        for d in f.readlines():
            device, outputs = d.strip().split(":")
            devices[device] = outputs.strip().split(" ")
    return devices


def compute_number_of_paths(
    device: str,
    devices: dict[str, list[str]],
    saved: dict[tuple[str, int], int],
    contains: int = -1,
) -> int:
    if device == "out":
        if contains == 1 | 2 or contains == -1:
            return 1
        return 0
    if (device, contains) in saved:
        return saved[(device, contains)]
    if contains >= 0:
        if device == "dac":
            contains |= 1
        if device == "fft":
            contains |= 2
    saved[(device, contains)] = 0
    for out in devices[device]:
        saved[(device, contains)] += compute_number_of_paths(
            out, devices, saved, contains
        )
    return saved[(device, contains)]


def compute_part_1(devices: dict[str, list[str]]) -> int:
    return compute_number_of_paths("you", devices, {})


def compute_part_2(devices: dict[str, list[str]]) -> int:
    return compute_number_of_paths("svr", devices, {}, 0)


def main() -> None:
    devices = get_input()
    solution_1 = compute_part_1(devices)
    solution_2 = compute_part_2(devices)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
