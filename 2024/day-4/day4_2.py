'''

day 4 part 2

'''

from typing import List


def check(file_text: List[str], idx):
    '''check the left'''
    line = file_text[idx]
    xmas_count = 0
    for i in range(len(line)):
        if i < 1 or i > len(line) - 2:
            continue
        if line[i] != 'a':
            continue
        upper_row = file_text[idx - 1]
        bot_row = file_text[idx + 1]
        if (
            upper_row[i - 1] == bot_row[i - 1] == 'm'
            and upper_row[i + 1] == bot_row[i + 1] == 's'
        ):
            xmas_count += 1
        elif (
            upper_row[i + 1] == bot_row[i + 1] == 'm'
            and upper_row[i - 1] == bot_row[i - 1] == 's'
        ):
            xmas_count += 1
        elif (
            upper_row[i - 1] == upper_row[i + 1] == 'm'
            and bot_row[i - 1] == bot_row[i + 1] == 's'
        ):
            xmas_count += 1
        elif (
            upper_row[i - 1] == upper_row[i + 1] == 's'
            and bot_row[i - 1] == bot_row[i + 1] == 'm'
        ):
            xmas_count += 1
        else:
            continue
    return xmas_count


with open('./day4.input', 'r') as file:
    file_text = file.read().strip().lower()
    file_text = file_text.split('\n')

xmas_count = 0
for i in range(len(file_text)):
    line = file_text[i]
    if i < 1:
        continue
    if i > len(file_text) - 2:
        continue
    xmas_count += check(file_text, i)

print(f'The number of XMAS is: {xmas_count}')
