'''

solution to location history problem

'''

from linked_list import LinkedList
from linked_list_node import Node


def get_linked_lists():
    '''get linked lists'''
    lll = LinkedList()
    rll = LinkedList()

    with open('./day1-1.input', 'r') as file:
        for line in file:
            l_node, r_node = [Node(int(val)) for val in line.strip().split()]
            lll.append(l_node)
            rll.append(r_node)
    return lll, rll


lll, rll = get_linked_lists()
distance_sum = 0
while not lll.is_empty() and not rll.is_empty():
    r_min = r_curr = rll.head
    l_min = l_curr = lll.head
    if len(lll) != len(rll):
        raise ValueError('The input file is not balanced')
    for i in range(len(lll)):
        if r_curr < r_min:
            r_min = r_curr
        if l_curr < l_min:
            l_min = l_curr
        r_curr = r_curr.next
        l_curr = l_curr.next
    distance_sum += abs(r_min.value - l_min.value)
    lll.remove(l_min)
    rll.remove(r_min)

print(f'The total distance between the lists: {distance_sum}')
