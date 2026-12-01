'''

Linked list module

'''

from linked_list_node import Node


class LinkedList:
    '''Linked list implementation'''

    def __init__(self, head: Node = None, tail: Node = None) -> None:
        '''dunder init method'''
        self.head = head
        self.tail = tail
        self.length = 0

    def append(self, node: Node) -> Node:
        '''appends a new node and returns the tail of the list'''
        if self.head is None:
            self.head = self.tail = node
        else:
            node.prev = self.tail
            self.tail.next = node
            self.tail = node
        self.length += 1
        return self.tail

    def remove(self, node: Node) -> Node:
        '''removes a node from the linked list'''
        if self.head is None:
            return None
        if node.prev is not None:
            node.prev.next = node.next
        else:
            self.head = node.next
        if node.next is not None:
            node.next.prev = node.prev
        else:
            self.tail = node.prev
        self.length -= 1
        node.reset()
        return node

    def is_empty(self) -> bool:
        '''checks if the list is empty'''
        return self.head is None or self.length == 0

    def __len__(self) -> int:
        '''gets the length of the linked list'''
        return self.length
