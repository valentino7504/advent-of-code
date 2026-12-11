package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	input := utils.ReadInput()
	pi := 2026
	fmt.Println("Part 1 Solution:", calculateTotal(pi, input))
	fmt.Println("Part 2 Solution:", solvePart2(pi, input))
}
