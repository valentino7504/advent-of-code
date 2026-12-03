package main

import (
	"fmt"
	"log"

	"aoc2026/utils"
)

func main() {
	inputText, err := utils.ReadInput()
	if err != nil {
		log.Fatal("error reading file")
	}

	fmt.Println("Part 1 Result:", countSquares(inputText))
	fmt.Println("Part 2 Result:", countRotatedSquares(inputText))
}
