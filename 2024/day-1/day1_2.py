'''

part 2 of day 1 solution

'''

from day1_1 import get_linked_lists
from linked_list import LinkedList

lll, rll = get_linked_lists()
seen = []


def scan(val: int, linked_list: LinkedList):
    '''returns the number of times a value is in a linked list'''
    value_count = 0
    current_node = linked_list.head
    for _ in range(len(linked_list)):
        if current_node.value == val:
            value_count += 1
        current_node = current_node.next
    return value_count


sim_score = 0
curr = lll.head
seen = []
for _ in range(len(lll)):
    if curr.value not in seen:
        seen.append(curr.value)
        value_count = scan(curr.value, rll)
        sim_score += curr.value * value_count
    curr = curr.next

print(f'Similarity score is: {sim_score}')
