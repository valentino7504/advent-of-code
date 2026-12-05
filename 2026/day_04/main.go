package main

import (
	"fmt"

	"aoc2026/utils"
)

func main() {
	barcodes := utils.ReadInput()

	fmt.Println("Part 1 Result:", findTotalInstructions(barcodes))
	fmt.Println("Part 2 Result:", findFewestForJointBarcode(barcodes))
}
