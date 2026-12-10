from copy import deepcopy

from .part1 import (
    TILE_COSTS,
    VALID_STEPS,
    Tile,
    check_neighbour_connection,
    get_possible_tiles,
    get_tile_constraints,
    solve_grid,
)

SEARCH_CALLS = 0


def is_obstruction(cell: str) -> bool:
    return cell == Tile.OBSTRUCTION.value


def is_valid_circuit(grid: list[list[str]]) -> bool:
    non_obstruction_count = 0
    start_point: tuple[int | None, int | None] = (None, None)
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            if not is_obstruction(grid[i][j]):
                non_obstruction_count += 1
                if start_point[0] is None and start_point[1] is None:
                    start_point = (i, j)
    if start_point[0] is None and start_point[1] is None:
        return True
    visited = set()
    stack = []
    stack.append(start_point)
    while len(stack) > 0:
        curr = stack.pop()
        if curr in visited:
            continue
        visited.add(curr)
        tile = grid[curr[0]][curr[1]]
        steps = VALID_STEPS.get(tile, None)
        if steps is None:
            return False
        for step in steps:
            if not check_neighbour_connection(grid, curr[0], curr[1], step):
                return False
            stack.append((curr[0] + step.value[0], curr[1] + step.value[1]))
    if len(visited) != non_obstruction_count:
        return False
    return True


def has_closed_subcircuit(grid: list[list[str]]) -> bool:
    non_obstruction_count = 0
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            if not is_obstruction(grid[i][j]):
                non_obstruction_count += 1
    visited = set()
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            if (
                is_obstruction(grid[i][j])
                or grid[i][j] == Tile.DAMAGED.value
                or (i, j) in visited
            ):
                continue
            stack = [(i, j)]
            counter = 0
            is_open = False
            while len(stack) > 0:
                curr = stack.pop()
                if curr in visited:
                    continue
                visited.add(curr)
                counter += 1
                tile = grid[curr[0]][curr[1]]
                steps = VALID_STEPS.get(tile, None)
                if steps is None:
                    return False
                for step in steps:
                    neighbour_conn = check_neighbour_connection(
                        grid, curr[0], curr[1], step
                    )
                    if not neighbour_conn:
                        is_open = True
                    else:
                        stack.append((curr[0] + step.value[0], curr[1] + step.value[1]))
            if not is_open and counter < non_obstruction_count:
                return True
    return False


def search_grid(grid: list[list[str]], depth: int = 0) -> list[list[str]] | None:
    global SEARCH_CALLS
    SEARCH_CALLS += 1
    remaining = sum(row.count(Tile.DAMAGED.value) for row in grid)

    if SEARCH_CALLS % 100 == 0:
        print(
            f"Calls: {SEARCH_CALLS:,} | Depth: {depth} | Unresolved tiles: {remaining}"
        )
    solved = solve_grid(grid)
    if not solved:
        return None
    if has_closed_subcircuit(grid):
        return None
    has_damaged_tiles = False
    start_tile = (-1, -1)
    min_possible_tiles = 7
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            if grid[i][j] == Tile.DAMAGED.value:
                constraints = get_tile_constraints(grid, i, j)
                tiles = get_possible_tiles(constraints)
                if len(tiles) < min_possible_tiles:
                    min_possible_tiles = len(tiles)
                    start_tile = (i, j)
                has_damaged_tiles = True
    if not has_damaged_tiles:
        if is_valid_circuit(grid):
            print("FOUND VALID CIRCUIT")
            return grid
        else:
            print("COMPLETE GRID REJECTED")
            return None
    else:
        r, c = start_tile
        constraints = get_tile_constraints(grid, r, c)
        tiles_to_try = get_possible_tiles(constraints)
        for tile in tiles_to_try:
            new_grid = deepcopy(grid)
            new_grid[r][c] = tile.value
            result = search_grid(new_grid, depth + 1)
            if result is None:
                continue
            return result
    return None


def calculate_cost2(lines: list[str]) -> int:
    grid = [list(line) for line in lines]
    solution = search_grid(grid)
    total_cost = 0
    if solution is None:
        raise ValueError("could not solve the grid")
    for i in range(len(solution)):
        for j in range(len(solution[i])):
            total_cost += TILE_COSTS.get(solution[i][j], 0) * (1 + i + j * 1000)
    return total_cost
