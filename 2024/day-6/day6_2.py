'''

day 6 part 2
my God this is such inefficient code - will have to optimize later when I
am more knowledgeable

'''

from day6_utils import find_start, walk_iterative, walk_loop

with open('./day6.input', 'r') as file:
    file_text = file.read().strip().split('\n')
start = find_start(file_text)


seen = set([])
visited = tuple(walk_iterative(file_text, '#'))

obstructions = set()
for position in visited:
    if position == start:
        continue
    y, x = position
    row = file_text[y]
    file_text[y] = file_text[y][:x] + '#' + file_text[y][x + 1 :]
    if walk_loop(file_text, '#'):
        obstructions.add(position)
    file_text[y] = row

print(f'The number of obstructions resulting in loop is: {len(obstructions)}')
