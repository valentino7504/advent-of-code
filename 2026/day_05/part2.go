package main

import (
	"maps"
	"slices"

	"aoc2026/utils"
)

func sumLessThanFiveDigits(microwave string) int {
	buttons := extractButtons(microwave)
	reachable := make(map[int]bool)

	queue := []int{0}
	reachable[0] = true

	for len(queue) > 0 {
		cur := queue[0]
		for _, btn := range buttons {
			newVal := press(btn, cur)
			if !reachable[newVal] && newVal <= 9999 {
				reachable[newVal] = true
				queue = append(queue, newVal)
			}
		}
		queue = queue[1:]
	}

	return utils.Sum(slices.Collect(maps.Keys(reachable)))
}
