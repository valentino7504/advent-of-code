package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	inputText := utils.ReadInput()

	fmt.Println("Part 1 Result:", countSquares(inputText))
	fmt.Println("Part 2 Result:", countRotatedSquares(inputText))
}
