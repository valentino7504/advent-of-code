package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	input := utils.ReadInput()

	fmt.Println("Part 1 Result:", getMinEccentricityNode(buildGraph(input)))
}
