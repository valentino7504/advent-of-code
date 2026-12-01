package main

import "container/heap"

// implement a min and max heap from hash map
type kv struct {
	key   string
	value int
}

type KVHeap []kv

func (h KVHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h KVHeap) Len() int {
	return len(h)
}

func (h *KVHeap) Push(x any) {
	*h = append(*h, x.(kv))
}

func (h *KVHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

type KVMaxHeap struct{ KVHeap }

func (h KVMaxHeap) Less(i, j int) bool {
	return h.KVHeap[i].value > h.KVHeap[j].value
}

type KVMinHeap struct{ KVHeap }

func (h KVMinHeap) Less(i, j int) bool {
	return h.KVHeap[i].value < h.KVHeap[j].value
}

func getHeap(m map[string]int, max bool) heap.Interface {
	var h heap.Interface

	if max {
		h = &KVMaxHeap{}
	} else {
		h = &KVMinHeap{}
	}
	for k, v := range m {
		heap.Push(h, kv{k, v})
	}
	return h
}
