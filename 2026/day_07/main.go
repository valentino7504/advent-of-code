package main

import (
	"fmt"
	"log"

	"aoc2026/utils"
)

func main() {
	inputText := utils.ReadInput()

	part1Solution := findShovel(inputText)
	if part1Solution == nil {
		log.Fatal("could not find shovel")
	}
	fmt.Printf("Part 1 solution: %d, %d\n", part1Solution.x, part1Solution.y)
}
