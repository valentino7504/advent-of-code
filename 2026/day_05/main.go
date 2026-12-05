package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	input := utils.ReadInput()
	fmt.Println("Part 1 Result:", sumReachable(input[0]))
	fmt.Println("Part 1 Result with alternative solution:", sumReachableVariable(input[0], 3))
	fmt.Println("Part 2 Result:", sumLessThanFiveDigits(input[0]))
}
