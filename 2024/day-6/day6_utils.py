'''
day 6 utils
'''

from typing import List, Set, Tuple


def find_start(file_text: List[str]) -> Tuple[int]:
    '''finds the start point'''
    for i in range(len(file_text)):
        row = file_text[i]
        for j in range(len(row)):
            if row[j] == '^':
                return i, j
    raise ValueError('No starting point found')


dirs = [(-1, 0), (0, 1), (1, 0), (0, -1)]


def walk_recursive(
    maze: List[str],
    wall: str,
    current: Tuple[int, int],
    seen: Set[Tuple[int, int]],
    dir_idx: int,
):
    '''walks through the maze'''
    dir = dirs[dir_idx]
    y, x = current
    if y == 0 or y == len(maze) - 1 or x == 0 or x == len(maze[0]) - 1:
        seen.add(current)
        return seen
    if maze[y + dir[0]][x + dir[1]] == wall:
        seen.add(current)
        return walk_recursive(
            maze, wall, current, seen, dir_idx + 1 if dir_idx <= 2 else 0
        )
    seen.add(current)
    next_cell = current[0] + dir[0], current[1] + dir[1]
    return walk_recursive(maze, wall, next_cell, seen, dir_idx)


def walk_iterative(maze: List[str], wall: str) -> Set[Tuple[int, int]]:
    '''Simulates the guard's movement iteratively.'''
    dirs = [(-1, 0), (0, 1), (1, 0), (0, -1)]
    start = find_start(maze)
    dir_idx = 0
    seen = set()
    current = start

    while True:
        seen.add(current)
        y, x = current
        if y == 0 or y == len(maze) - 1 or x == 0 or x == len(maze[0]) - 1:
            break
        dy, dx = dirs[dir_idx]
        next_cell = (y + dy, x + dx)
        ny, nx = next_cell
        if maze[ny][nx] == wall:
            dir_idx = (dir_idx + 1) % 4
        else:
            current = next_cell
    return seen


def walk_loop(maze: List[str], wall: str) -> bool:
    '''Check if guard is walking in a loop'''
    dirs = [(-1, 0), (0, 1), (1, 0), (0, -1)]
    start = find_start(maze)
    dir_idx = 0
    seen = set()
    current = start
    while True:
        if (current, dir_idx) in seen:
            return True
        seen.add((current, dir_idx))
        y, x = current
        if y == 0 or y == len(maze) - 1 or x == 0 or x == len(maze[0]) - 1:
            break
        dy, dx = dirs[dir_idx]
        ny, nx = y + dy, x + dx
        if maze[ny][nx] == wall:
            dir_idx = (dir_idx + 1) % 4
        else:
            current = ny, nx
    return False
