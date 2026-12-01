'''

Linked list node

'''

from __future__ import annotations


class Node:
    '''Linked list node'''

    def __init__(self, value: int) -> None:
        '''initialises the node'''
        self.value = value
        self.next: Node = None
        self.prev: Node = None

    def reset(self) -> None:
        '''resets a node to the default state'''
        self.prev = None
        self.next = None

    def __eq__(self, node: Node) -> bool:
        '''equality method'''
        if not isinstance(node, Node):
            raise TypeError('node to be compared must be a Node')
        return self.value == node.value

    def __lt__(self, node: Node) -> bool:
        '''less than method'''
        if not isinstance(node, Node):
            raise TypeError('node to be compared must be a Node')
        return self.value < node.value

    def __gt__(self, node: Node) -> bool:
        '''greater than method'''
        if not isinstance(node, Node):
            raise TypeError('node to be compared must be a Node')
        return self.value > node.value
