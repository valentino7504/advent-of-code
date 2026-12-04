package main

import "strings"

func reassembleBarcodes(barcodes []string) string {
	longBarcode := strings.Join(barcodes, "")
	return longBarcode
}

func findFewestForJointBarcode(barcodes []string) int {
	longBarcode := reassembleBarcodes(barcodes)
	return findFewestNoInstructions(longBarcode)
}
