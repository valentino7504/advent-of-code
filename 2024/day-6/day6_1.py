'''

AoC day 6 part 1

'''

from day6_utils import find_start, walk_iterative

with open('./day6.input', 'r') as file:
    file_text = file.read().strip().split('\n')
start = find_start(file_text)


seen = set([])
visited = walk_iterative(file_text, '#')
print(len(visited))
