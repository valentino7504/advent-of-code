'''

day 5 part 2

'''

from collections import deque

from day_5_utils import find_middle, find_valid_updates, intify

with open('./day5.input', 'r') as file:
    rule_text, update_text = file.read().strip().split('\n\n')

updates = [intify(update.split(',')) for update in update_text.split('\n')]
rule_set = [tuple(intify(rule.split('|'))) for rule in rule_text.split('\n')]
middle_count = 0

valid_updates = find_valid_updates(updates, rule_set)

for i in range(len(updates)):
    if i in valid_updates:
        continue
    deps = {}
    update = updates[i]
    for rule in rule_set:
        if rule[0] not in update or rule[1] not in update:
            continue
        if rule[0] not in deps.keys():
            deps[rule[0]] = {'before': [], 'after': []}
        if rule[1] not in deps.keys():
            deps[rule[1]] = {'before': [], 'after': []}
        deps[rule[0]]['after'].append(rule[1])
        deps[rule[1]]['before'].append(rule[0])
    dep_count = {key: len(value['before']) for key, value in deps.items()}
    queue = deque([key for key in deps if dep_count[key] == 0])
    sorted_pages = []
    while queue:
        page = queue.popleft()
        sorted_pages.append(page)
        for after_page in deps[page]['after']:
            dep_count[after_page] -= 1
            if dep_count[after_page] == 0:
                queue.append(after_page)
    if len(sorted_pages) == len(update):
        middle_count += find_middle(sorted_pages)

print(f'The sum of middle pages is: {middle_count}')
