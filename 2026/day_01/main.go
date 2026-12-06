package main

import (
	"container/heap"
	"fmt"

	"aoc2026/utils"
)

func main() {
	input := utils.ReadInput()
	counts := make(map[string]int)
	for _, val := range input {
		// Go automatically assigns nil value for a data type in maps so no need to check
		counts[val]++
	}
	maxHeap := getHeap(counts, true)
	minHeap := getHeap(counts, false)
	mulMax := 1
	mulMin := 1
	for range 3 {
		mulMax *= utils.MustAtoi(heap.Pop(maxHeap).(kv).key)

		mulMin *= utils.MustAtoi(heap.Pop(minHeap).(kv).key)
	}
	fmt.Println("Part 1 Result:", mulMax)
	fmt.Println("Part 2 Result:", mulMin)
}
