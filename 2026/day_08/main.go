package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	input := utils.ReadInput()

	fmt.Println("Part 1 Solution:", getPasswordNaive(input))
	fmt.Println("Part 2 Solution:", getPasswordOptimised(input))
}
