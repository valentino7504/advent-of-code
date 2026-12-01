'''

day 7 part 2

'''

from day7_utils import apply_combinations, generate_combinations, load_input

valid_results = 0
for result, args in load_input('real'):
    combinations = generate_combinations(args, 3)
    for comb in combinations:
        if apply_combinations(args, comb, result):
            valid_results += result
            break

print(f'The sum of valid results is: {valid_results}')
