'''

utils

'''

from typing import List, Tuple


def find_middle(update: List[int]) -> int:
    '''find middle index'''
    n = len(update)
    return update[(n - 1) // 2]


def intify(update: List[str]):
    '''intifys the list'''
    return [int(val) for val in update]


def find_valid_updates(
    updates: List[List[int]], rule_set: List[Tuple[int]]
) -> List[int]:
    '''finds the index of valid updates'''
    valid_updates = []
    for i in range(len(updates)):
        update = updates[i]
        valid = True
        for rule in rule_set:
            if not valid:
                break
            if all(page in update for page in rule):
                valid = update.index(rule[0]) < update.index(rule[1])
        if valid:
            valid_updates.append(i)
    return set(valid_updates)
