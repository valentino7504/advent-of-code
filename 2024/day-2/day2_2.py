'''

day 2 part 2 solution

'''

from typing import List


def is_valid_sequence(report: List[int]):
    '''checks if a report is valid'''
    is_increasing = True
    is_decreasing = True
    valid_diff = True
    for i in range(1, len(report)):
        if report[i] <= report[i - 1]:
            is_increasing = False
        if report[i] >= report[i - 1]:
            is_decreasing = False
        diff = abs(report[i] - report[i - 1])
        if diff < 1 or diff > 3:
            valid_diff = False
        if (not is_increasing and not is_decreasing) or not valid_diff:
            return False
    return True


with open('./day2.input', 'r') as file:
    valid_reports = 0
    for line in file:
        is_increasing = True
        is_decreasing = True
        valid = True
        report = list(map(int, line.split()))
        if len(report) == 1:
            valid_reports += 1
            continue
        if is_valid_sequence(report):
            valid_reports += 1
            continue
        for i in range(len(report)):
            new_report = report[:i] + report[i + 1 :]
            if is_valid_sequence(new_report):
                valid_reports += 1
                break
print(f'The number of safe input reports is: {valid_reports}')
