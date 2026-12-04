package main

import (
	"fmt"
	"log"

	"aoc2026/utils"
)

func main() {
	barcodes, err := utils.ReadInput()
	if err != nil {
		log.Fatal("Failed to read input")
	}

	fmt.Println("Part 1 Result:", findTotalInstructions(barcodes))
	fmt.Println("Part 2 Result:", findFewestForJointBarcode(barcodes))
}
