package main

func isCompatible(chunk1 string, chunk2 string) bool {
	shorterLength := min(len(chunk1), len(chunk2))
	for i := range shorterLength {
		if chunk1[i] != chunk2[i] && chunk1[i] != '?' && chunk2[i] != '?' {
			return false
		}
	}
	return true
}

func isValidLength(barcode string, length int) bool {
	n := len(barcode)
	noChunks := n / length
	if n%length != 0 {
		noChunks += 1
	}
	for i := range noChunks {
		var chunk1 string
		s1 := i * length
		e1 := (i * length) + length
		if e1 > len(barcode) {
			chunk1 = barcode[s1:]
		} else {
			chunk1 = barcode[s1:e1]
		}
		for j := i + 1; j < noChunks; j++ {
			var chunk2 string
			s2 := j * length
			e2 := (j * length) + length
			if e2 > len(barcode) {
				chunk2 = barcode[s2:]
			} else {
				chunk2 = barcode[s2:e2]
			}
			if !isCompatible(chunk1, chunk2) {
				return false
			}
		}
	}
	return true
}

func findFewestNoInstructions(barcode string) int {
	instructions := 1
	for instructions < len(barcode) {
		if isValidLength(barcode, instructions) {
			return instructions
		}
		instructions++
	}
	return instructions
}

func findTotalInstructions(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += findFewestNoInstructions(barcode)
	}
	return total
}
