import heapq
from bisect import bisect_right


def get_input() -> tuple[list[tuple[int, int]], list[int]]:
    heap = []
    heapq.heapify(heap)
    ids = []
    ids_active = False
    with open("input.txt") as f:
        for line in f.readlines():
            if not ids_active and line == "\n":
                ids_active = True
                continue
            if not ids_active:
                start_id, end_id = list(map(int, line.strip().split("-")))
                heapq.heappush(heap, (start_id, end_id))
            else:
                ids.append(int(line))
    ranges = []
    last_range = (-1, -1)
    size = len(heap)
    for _ in range(size):
        m_range = heapq.heappop(heap)
        if last_range[1] >= m_range[0] - 1:
            if m_range[1] <= last_range[1]:
                continue
            else:
                ranges[-1] = (last_range[0], m_range[1])
                last_range = (last_range[0], m_range[1])
        else:
            ranges.append(m_range)
            last_range = m_range
    return ranges, ids


def compute_part_1(ranges: list[tuple[int, int]], ids: list[int]) -> int:
    available = 0
    for m_id in ids:
        index = bisect_right(ranges, (m_id, 1))
        if index == 0:
            continue
        m_range = ranges[index - 1]
        if m_range[0] <= m_id <= m_range[1]:
            available += 1
    return available


def compute_part_2(ranges: list[tuple[int, int]]) -> int:
    total = 0
    for m_range in ranges:
        total += m_range[1] - m_range[0] + 1
    return total


def main() -> None:
    ranges, ids = get_input()
    solution_1 = compute_part_1(ranges, ids)
    solution_2 = compute_part_2(ranges)
    print(f"Part 01:  {solution_1}")
    print(f"Part 02:  {solution_2}")


if __name__ == "__main__":
    main()
