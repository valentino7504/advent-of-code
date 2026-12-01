'''

day 2 part 1 solution

'''

with open('./day2.input', 'r') as file:
    valid_reports = 0
    for line in file:
        is_increasing = True
        is_decreasing = True
        valid = True
        report = tuple(map(int, line.split()))
        if len(report) == 1:
            valid_reports += 1
            continue
        i = 1
        while (is_decreasing or is_increasing) and valid and i < len(report):
            if report[i] <= report[i - 1]:
                is_increasing = False
            if report[i] >= report[i - 1]:
                is_decreasing = False
            diff = abs(report[i] - report[i - 1])
            if diff < 1 or diff > 3:
                valid = False
            i += 1
        if (is_decreasing or is_increasing) and valid:
            valid_reports += 1
print(f'The number of safe input reports is: {valid_reports}')
