package main

import (
	"container/heap"
	"fmt"
	"log"
	"strconv"

	"aoc2026/utils"
)

func main() {
	input, err := utils.ReadInput()
	if err != nil {
		log.Fatal("unable to read file input")
	}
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
		maxVal, err := strconv.Atoi(heap.Pop(maxHeap).(kv).key)
		if err != nil {
			log.Fatal("unable to parse value into integer for max heap")
		}
		mulMax *= maxVal
		minVal, err := strconv.Atoi(heap.Pop(minHeap).(kv).key)
		if err != nil {
			log.Fatal("unable to parse value into integer for min heap")
		}
		mulMin *= minVal
	}
	fmt.Println("Part 1 Result:", mulMax)
	fmt.Println("Part 2 Result:", mulMin)
}
