'''

day 4 solution for advent of code

'''

from typing import List


def check_horizontal(line: str) -> int:
    '''checks horizontally'''
    if len(line) < 4:
        return 0
    xmas_count = 0
    n = len(line)
    for i in range(n):
        if line[i] != 'x':
            continue
        if i > 2 and line[i - 3 : i] == 'sam':
            xmas_count += 1
        if i < n - 3 and line[i + 1 : i + 4] == 'mas':
            xmas_count += 1
    return xmas_count


def top_check(file_text: List[str], idx: int) -> int:
    '''checks the top'''
    if idx < 3 or len(file_text) < 4:
        return 0
    xmas_count = 0
    line = file_text[idx]
    n = len(line)
    idxs = (1, 2, 3)
    for i in range(n):
        if line[i] != 'x':
            continue
        if ''.join(file_text[idx - j][i] for j in idxs) == 'mas':
            xmas_count += 1
        if (
            i >= 3
            and ''.join(file_text[idx - j][i - j] for j in idxs) == 'mas'
        ):
            xmas_count += 1
        if (
            i <= n - 4
            and ''.join(file_text[idx - j][i + j] for j in idxs) == 'mas'
        ):
            xmas_count += 1
    return xmas_count


def bottom_check(file_text: List[str], idx: int) -> int:
    '''checks the bottom'''
    if idx > len(file_text) - 4 or len(file_text) < 4:
        return 0
    xmas_count = 0
    idxs = (1, 2, 3)
    line = file_text[idx]
    n = len(line)
    for i in range(n):
        if line[i] != 'x':
            continue
        if ''.join(file_text[idx + j][i] for j in idxs) == 'mas':
            xmas_count += 1
        if (
            i <= n - 4
            and ''.join(file_text[idx + j][i + j] for j in idxs) == 'mas'
        ):
            xmas_count += 1
        if i > 2 and ''.join(file_text[idx + j][i - j] for j in idxs) == 'mas':
            xmas_count += 1
    return xmas_count


file_text = None


with open('./day4.input', 'r') as file:
    file_text = file.read().strip().lower()
    file_text = file_text.split('\n')

xmas_count = 0
for i in range(len(file_text)):
    line = file_text[i]
    xmas_count += check_horizontal(line)
    xmas_count += top_check(file_text, i)
    xmas_count += bottom_check(file_text, i)

print(f'The number of XMAS is: {xmas_count}')
