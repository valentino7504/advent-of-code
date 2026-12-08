package main

import "math"

func getCharAt(seed string, index int) byte {
	seedLength := len(seed)
	// don't forget that params.start is one indexed not zero
	index -= 1

	for index >= seedLength {
		noCharsToAdd := index + 1 - seedLength
		// this calculates which specific expansion introduced the target index
		stage := int(math.Ceil((math.Sqrt(8*float64(noCharsToAdd)+1) - 1) / 2))
		// this uses the triangular number formula to calculate the length before this stage
		lenBeforeStage := (((stage - 1) * stage) / 2) + seedLength // also is the starting index of the target stage
		offset := index - lenBeforeStage
		// stage n starts at index n - 1 and has length n, making its last index n - 1 + n - 1
		// so in reverse order, we subtract the offset from the end index which is 2n - 2
		index = 2*stage - 2 - offset
	}
	return seed[index]
}

func getPasswordOptimised(lines []string) string {
	params := getPasswordParams(lines)
	params.start += 100000000000000
	bytesArr := make([]byte, params.length)
	for i := range bytesArr {
		bytesArr[i] = getCharAt(params.seed, params.start+i)
	}
	return string(bytesArr)
}
