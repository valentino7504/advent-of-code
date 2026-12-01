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


mul_sum = 0
muls = re.finditer(r'mul\((\d+),(\d+)\)', file_text)
for match in muls:
    match = str(match.group())
    args = match.lstrip('mul(').rstrip(')').split(',')
    mul_sum += multiply(args)

print(f'The result of the multiplications is: {mul_sum}')
