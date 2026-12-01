'''

utils functions for day 7

'''

from typing import List, Tuple


def ter(num: int) -> str:
    '''converts to base 3'''
    if num == 0:
        return '0'
    result = []
    while num > 0:
        result.append(num % 3)
        num //= 3
    return ''.join(str(digit) for digit in result[::-1])


def load_input(env: str) -> Tuple[int, List[int]]:
    '''load input for day 7 tasks'''
    if env.lower() == 'test':
        file_str = './test.input'
    else:
        file_str = './day7.input'
    with open(file_str, 'r') as file:
        file_text = file.read().strip()
    lines = file_text.split('\n')
    for line in lines:
        sep = line.split(': ')
        result = int(sep[0])
        args = [int(arg) for arg in sep[1].split(' ')]
        yield result, args


def pad(num_str: str, slots: int) -> str:
    '''pads a number string'''
    return num_str.zfill(slots)


def generate_combinations(args: List[int], base: int) -> Tuple[str]:
    '''generate possible operator combinations'''
    slots = len(args) - 1
    n = base**slots
    combinations = []
    for i in range(n):
        if base == 2:
            combinations.append(pad(bin(i)[2:], slots))
        else:
            combinations.append(pad(ter(i), slots))
    return tuple(combinations)


def apply_combinations(args: List[int], combination: str, target: int) -> bool:
    '''applies a combination'''
    total = args[0]
    for digit, arg in zip(combination, args[1:]):
        if digit == '0':
            total += arg
        elif digit == '1':
            total *= arg
        else:
            total = int(str(total) + str(arg))
        if total > target:
            return False
    if total == target:
        return True
    return False
