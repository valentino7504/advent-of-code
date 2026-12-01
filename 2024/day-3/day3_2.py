'''

regex matching

'''

import re
from typing import List


def multiply(args: List[str]):
    '''multiply args'''
    return int(args[0]) * int(args[1])


file_text = None
with open('./day3.input', 'r') as file:
    file_text = file.read()
file_text = str(re.sub(r'\s+', '', file_text))

mul_sum = 0
matches = re.finditer(r"mul\(\d+,\d+\)|do\(\)|don't\(\)", file_text)
enabled = True
for match in matches:
    match = str(match.group())
    if match == 'do()':
        if not enabled:
            enabled = True
    elif match == 'don\'t()':
        if enabled:
            enabled = False
    else:
        if enabled:
            mul_sum += multiply(match.lstrip('mul(').rstrip(')').split(','))

print(f'The result of the multiplications is: {mul_sum}')
