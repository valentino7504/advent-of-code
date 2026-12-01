'''

day 5 part 1

'''

from day_5_utils import find_middle, find_valid_updates, intify

with open('./day5.input', 'r') as file:
    rule_text, update_text = file.read().strip().split('\n\n')

updates = [intify(update.split(',')) for update in update_text.split('\n')]
rule_set = [tuple(intify(rule.split('|'))) for rule in rule_text.split('\n')]

middle_count = 0
valid_idxs = find_valid_updates(updates, rule_set)
middle_count += sum(
    [find_middle(updates[i]) for i in range(len(updates)) if i in valid_idxs]
)
print(f'The sum of all the middle points is: {middle_count}')
