from utils import read_input

from .part1 import calculate_cost
from .part2 import calculate_cost2

input_text: list[str] = read_input()

print(f"Part 1 solution: {calculate_cost(input_text)}")
print(f"Part 2 solution: {calculate_cost2(input_text)}")
