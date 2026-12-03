// solution for part 2 - logic within assumes that waypoints are always unique
package main

func countChars(program string) map[rune]int {
	charCounts := make(map[rune]int)
	for _, char := range program {
		charCounts[char]++
	}
	return charCounts
}

func furthestFirstOrder(sequence string) []rune {
	order := []rune(sequence)
	lo, hi := 1, len(order)-1
	for lo < hi {
		order[lo], order[hi] = order[hi], order[lo]
		lo++
		hi--
	}
	return order
}

func arrangedDistance(sequence string, program string) int {
	order := furthestFirstOrder(sequence)
	counts := countChars(program)
	n := len(sequence) // can simply use wrap around logic since kinds of waypoints are unique
	charIndexes := generateCharacterIdxMap(sequence)
	runes := []rune(sequence)

	totalDistance := 0
	// we always start from r being the first letter of my "sequence". comes even before the input
	prev := runes[0]

	for _, char := range order {
		if charCount, ok := counts[char]; ok {
			distanceFromPrev := calculateDistance(charIndexes, sequence, prev, char)
			totalDistance += distanceFromPrev + n*(charCount-1)
			prev = char
		}
	}
	return totalDistance
}
