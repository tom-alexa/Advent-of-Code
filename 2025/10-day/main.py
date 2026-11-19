import numpy as np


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


def count_presses(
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
        presses = count_presses(state, buttons, diagram, currently_active, saved, d + 1)
        if presses >= 0 and (least_presses < 0 or presses < least_presses):
            least_presses = presses + 1
        change_state(state, buttons[i])
    currently_active.remove(t_state)
    saved[t_state] = least_presses
    return saved[t_state]


def create_permutations(n: int, previous_permutations: list[bool]) -> list[list[bool]]:
    permutations = []
    if n == 0:
        return [previous_permutations]
    if n == 1:
        return [previous_permutations + [False], previous_permutations + [True]]

    new_preper_1 = previous_permutations + [False]
    new_preper_2 = previous_permutations + [True]
    next_per1 = create_permutations(n - 1, new_preper_1)
    next_per2 = create_permutations(n - 1, new_preper_2)
    permutations = permutations + next_per1 + next_per2

    return permutations


def create_active_buttons(
    machine: list[tuple[int]], permutations: list[list[bool]]
) -> list[set[int]]:
    all_active_buttons = []
    for permutation in permutations:
        active_buttons = set()
        for i in range(len(machine)):
            if permutation[i]:
                active_buttons.add(i)
        all_active_buttons.append(active_buttons)
    return all_active_buttons


# Returns: all -> machine -> (buttons, effects, size)
def calculate_subset_effects(
    buttons: list[list[tuple]],
    requiremets: list[tuple[int]],
) -> list[list[tuple[set[int], list[int], int]]]:
    effects = []
    for i in range(len(buttons)):
        machine = buttons[i]
        machine_buttons_effects_and_size = []
        permutations = create_permutations(len(machine), [])
        active_buttons = create_active_buttons(machine, permutations)
        for current_active in active_buttons:
            effect = [0] * len(requiremets[i])
            for i_button in current_active:
                button = machine[i_button]
                for eff in button:
                    effect[eff] += 1
            machine_buttons_effects_and_size.append(
                (current_active, effect, len(current_active))
            )
        effects.append(machine_buttons_effects_and_size)

    return effects


def cost(
    subset_effects: list[tuple[set[int], list[int], int]],
    requirements: np.ndarray,
    memoization: dict[tuple[int], int],
) -> int:

    if sum(requirements) == 0:
        return 0

    tuple_requirements = tuple(requirements)
    if tuple_requirements in memoization:
        return memoization[tuple_requirements]

    best_cost = 2**16
    for effects in subset_effects:
        valid = True
        for i in range(len(effects[1])):
            if (effects[1][i] % 2) != (requirements[i] % 2):
                valid = False
                break
        if not valid:
            continue
        for i in range(len(effects[1])):
            if effects[1][i] > requirements[i]:
                valid = False
                break
        if not valid:
            continue

        s = effects[2]
        remaining = (requirements - np.array(effects[1])) / 2
        cur_cost = s + 2 * cost(subset_effects, remaining, memoization)
        if cur_cost < best_cost:
            best_cost = cur_cost

    memoization[tuple_requirements] = best_cost
    return best_cost


def compute_part_1(diagrams: list[tuple], buttons: list[list[tuple]]) -> int:
    total = 0
    for i in range(len(diagrams)):
        diagram = diagrams[i]
        m_buttons = buttons[i]
        state = [False] * len(diagram)
        total += count_presses(state, m_buttons, diagram, set(), {}, 0)
    return total


def compute_part_2(
    subset_effects: list[list[tuple[set[int], list[int], int]]],
    requirements: list[tuple],
) -> int:
    n = 0
    for i in range(len(requirements)):
        n += cost(subset_effects[i], np.array(requirements[i]), {})
    return n


def main() -> None:
    diagrams, buttons, requirements = get_input()
    subset_effects = calculate_subset_effects(buttons, requirements)
    solution_1 = compute_part_1(diagrams, buttons)
    solution_2 = compute_part_2(subset_effects, requirements)
    print(f"Part 01: {solution_1}")
    print(f"Part 02: {solution_2}")


if __name__ == "__main__":
    main()
