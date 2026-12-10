from enum import Enum


class Step(Enum):
    UP = (-1, 0)
    DOWN = (1, 0)
    LEFT = (0, -1)
    RIGHT = (0, 1)


class Tile(Enum):
    OBSTRUCTION = "#"
    DAMAGED = "."
    VERTICAL = "|"
    HORIZONTAL = "-"
    DOWN_RIGHT = "F"
    DOWN_LEFT = "7"
    UP_RIGHT = "L"
    UP_LEFT = "J"


VALID_STEPS: dict[str, set[Step]] = {
    Tile.VERTICAL.value: {Step.UP, Step.DOWN},
    Tile.HORIZONTAL.value: {Step.LEFT, Step.RIGHT},
    Tile.DOWN_RIGHT.value: {Step.DOWN, Step.RIGHT},
    Tile.DOWN_LEFT.value: {Step.DOWN, Step.LEFT},
    Tile.UP_RIGHT.value: {Step.UP, Step.RIGHT},
    Tile.UP_LEFT.value: {Step.UP, Step.LEFT},
}

OPPOSITE_STEP: dict[Step, Step] = {
    Step.UP: Step.DOWN,
    Step.DOWN: Step.UP,
    Step.LEFT: Step.RIGHT,
    Step.RIGHT: Step.LEFT,
}

TILE_COSTS: dict[str, int] = {
    Tile.VERTICAL.value: 2,
    Tile.HORIZONTAL.value: 3,
    Tile.DOWN_RIGHT.value: 5,
    Tile.DOWN_LEFT.value: 7,
    Tile.UP_RIGHT.value: 11,
    Tile.UP_LEFT.value: 13,
}


def check_neighbour(
    grid: list[list[str]], row: int, column: int, step: Step
) -> str | None:
    if column == 0 and step == Step.LEFT:
        return None
    if row == 0 and step == Step.UP:
        return None
    if column == len(grid[0]) - 1 and step == Step.RIGHT:
        return None
    if row == len(grid) - 1 and step == Step.DOWN:
        return None
    d_row, d_column = step.value
    return grid[row + d_row][column + d_column]


def check_available_move(
    grid: list[list[str]], row: int, column: int, step: Step
) -> bool | None:
    tile_str: str = grid[row][column]
    if tile_str == Tile.OBSTRUCTION.value:
        return False
    if check_neighbour(grid, row, column, step) is None:
        return False
    if VALID_STEPS.get(tile_str, None) is None:
        return None
    return step in VALID_STEPS[tile_str]


def check_neighbour_connection(
    grid: list[list[str]], row: int, column: int, step: Step
) -> bool | None:
    neighbour = check_neighbour(grid, row, column, step)
    if neighbour is None:
        return False
    if neighbour == Tile.OBSTRUCTION.value:
        return False
    if neighbour == Tile.DAMAGED.value:
        return None
    return check_available_move(
        grid, row + step.value[0], column + step.value[1], OPPOSITE_STEP[step]
    )


def get_tile_constraints(
    grid: list[list[str]], row: int, column: int
) -> dict[Step, bool | None]:
    steps = {Step.UP, Step.DOWN, Step.RIGHT, Step.LEFT}
    constraints: dict[Step, bool | None] = {}
    for step in steps:
        curr_check = check_available_move(grid, row, column, step)
        neighbour_check = check_neighbour_connection(grid, row, column, step)
        if (
            curr_check is True
            and neighbour_check is False
            or curr_check is False
            and neighbour_check is True
        ):
            raise ValueError(
                f"one is asking for a move the other cannot provide {row}, {column}"
            )
        elif curr_check is None and neighbour_check is None:
            constraints[step] = None
        elif curr_check is False or neighbour_check is False:
            constraints[step] = False
        else:
            constraints[step] = True
    return constraints


def get_possible_tiles(constraints: dict[Step, bool | None]) -> list[Tile]:
    steps = {Step.UP, Step.DOWN, Step.RIGHT, Step.LEFT}
    tiles = {
        Tile.VERTICAL,
        Tile.HORIZONTAL,
        Tile.UP_LEFT,
        Tile.UP_RIGHT,
        Tile.DOWN_LEFT,
        Tile.DOWN_RIGHT,
    }
    result_tiles: list[Tile] = []
    for tile in tiles:
        valid = True
        possible_steps = VALID_STEPS[tile.value]
        for step in possible_steps:
            if constraints[step] is False:
                valid = False
                break
        not_connected = steps.difference(VALID_STEPS[tile.value])
        for step in not_connected:
            if constraints[step] is True:
                valid = False
                break
        if valid:
            result_tiles.append(tile)
    return result_tiles


def solve_grid(grid: list[list[str]]) -> bool:
    while True:
        changed = False
        for i in range(len(grid)):
            for j in range(len(grid[i])):
                if grid[i][j] != Tile.DAMAGED.value:
                    continue
                tile_constraints = get_tile_constraints(grid, i, j)
                possible_tiles = get_possible_tiles(tile_constraints)
                if len(possible_tiles) == 1:
                    grid[i][j] = possible_tiles[0].value
                    changed = True
                elif len(possible_tiles) == 0:
                    return False
        if changed is False:
            break
    return True


def calculate_cost(lines: list[str]) -> int:
    grid = [list(line) for line in lines]
    _ = solve_grid(grid)
    total_cost = 0
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            tile_cost = TILE_COSTS.get(grid[i][j], 0)
            total_cost += tile_cost * (1 + i + j * 1000)
    return total_cost
