package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	inputText := utils.ReadInput()
	start := 0
	regions := make([][]string, 0)

	for i, line := range inputText {
		if len(line) == 0 {
			regions = append(regions, inputText[start:i])
			start = i + 1
		}
	}
	regions = append(regions, inputText[start:])

	fmt.Println("Part 1 Solution:", getMultiplierForRegions(regions))
}
