def get_input() -> tuple[list[tuple], list[list[tuple]], list[tuple]]:
    diagrams = []
    buttons = []
    requirements = []
    with open("input.txt", "r") as f:
        for l in f.readlines():
            l_split = l.strip().split()
            diagrams.append(
                tuple([True if x == "#" else False for x in list(l_split[0][1:-1])])
            )
            buttons.append([tuple(map(int, x[1:-1].split(","))) for x in l_split[1:-1]])
            requirements.append(tuple(map(int, l_split[-1][1:-1].split(","))))
    return diagrams, buttons, requirements


def change_state(
    state: list[bool] | list[int],
    button: tuple,
    is_level: bool = False,
    reset: bool = False,
) -> None:
    for a in button:
        if is_level:
            state[a] += 1 if not reset else -1
        else:
            state[a] = not state[a]


def count_presses_1(
    state: list[bool],
    buttons: list[tuple],
    diagram: tuple,
    currently_active: set,
    saved: dict[tuple, int],
    d: int,
) -> int:
    t_state = tuple(state)
    if t_state == diagram:
        return 0
    if t_state in saved:
        return saved[t_state]
    if t_state in currently_active:
        return -1
    if d > 100:
        return -1
    currently_active.add(t_state)
    least_presses = -1
    for i in range(len(buttons)):
        change_state(state, buttons[i])
        presses = count_presses_1(
            state, buttons, diagram, currently_active, saved, d + 1
        )
        if presses >= 0 and (least_presses < 0 or presses < least_presses):
            least_presses = presses + 1
        change_state(state, buttons[i])
    currently_active.remove(t_state)
    saved[t_state] = least_presses
    return saved[t_state]


def compute_part_1(diagrams: list[tuple], buttons: list[list[tuple]]) -> int:
    total = 0
    for i in range(len(diagrams)):
        diagram = diagrams[i]
        m_buttons = buttons[i]
        state = [False] * len(diagram)
        total += count_presses_1(state, m_buttons, diagram, set(), {}, 0)
    return total


def count_presses_2(
    level: list[int],
    buttons: list[tuple],
    requirements: tuple,
    currently_active: set,
    saved: dict[tuple, int],
    d: int,
) -> int:
    t_level = tuple(level)
    if t_level == requirements:
        return 0
    if t_level in saved:
        return saved[t_level]
    if t_level in currently_active:
        return -1
    for i in range(len(t_level)):
        if t_level[i] > requirements[i]:
            return -1
    if d > 100:
        return -1
    currently_active.add(t_level)
    least_presses = -1
    for i in range(len(buttons)):
        change_state(level, buttons[i], True)
        presses = count_presses_2(
            level, buttons, requirements, currently_active, saved, d + 1
        )
        if presses >= 0 and (least_presses < 0 or presses < least_presses):
            least_presses = presses + 1
        change_state(level, buttons[i], True, True)
    currently_active.remove(t_level)
    saved[t_level] = least_presses
    return saved[t_level]


def compute_part_2(
    buttons: list[list[tuple]],
    requirements: list[tuple],
) -> int:
    total = 0
    saved = {}
    for i in range(len(requirements)):
        requirement = requirements[i]
        m_buttons = buttons[i]
        level = [0] * len(requirement)
        total += count_presses_2(level, m_buttons, requirement, set(), saved, 0)
    return total


def main() -> None:
    diagrams, buttons, requirements = get_input()
    solution_1 = compute_part_1(diagrams, buttons)
    solution_2 = compute_part_2(buttons, requirements)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
