package main

import (
	"fmt"
	"log"

	"aoc2026/utils"
)

func main() {
	const SEQUENCE_STR = "roygbv"

	inputText, err := utils.ReadInput()
	if err != nil {
		log.Fatal("failed to read input")
	}
	program := inputText[0]

	err = validateProgram(SEQUENCE_STR, program)
	if err != nil {
		log.Fatal(err)
	}

	partOneDistance := calculateTotalDistance(SEQUENCE_STR, program)
	partTwoDistance := arrangedDistance(SEQUENCE_STR, program)

	fmt.Println("Part 1 Result:", partOneDistance)
	fmt.Println("Part 2 Result:", partTwoDistance)
}
