// part 1 solution
// sequence is a circle of 6 positions and getting the distance is simply understanding
// the distance between each pair of letters in the program measured forward
// in the roygbv circle. a round trip is 6 instead of 0 btw (as stipulated). also added
// a map containing the already calculated individual combo distances to avoid repeating
// the same calculation. it is also lazily calculated based on whether that combo has
// been encountered or not
package main

import (
	"fmt"
	"unicode/utf8"
)

func validateProgram(sequence string, program string) error {
	charMap := generateCharacterIdxMap(sequence)
	for _, char := range program {
		if _, ok := charMap[char]; !ok {
			return fmt.Errorf("character %q is not in the sequence", char)
		}
	}
	return nil
}

func calculateDistance(
	charIndexes map[rune]int,
	str string,
	currentLetter rune,
	targetLetter rune,
) int {
	n := utf8.RuneCountInString(str)
	currentIdx := charIndexes[currentLetter]
	targetIdx := charIndexes[targetLetter]
	if targetIdx > currentIdx {
		return targetIdx - currentIdx
	}
	return targetIdx - (currentIdx - n)
}

// assumes a string with unique characters
func generateCharacterIdxMap(sequence string) map[rune]int {
	char_idxs := make(map[rune]int)
	for idx, char := range []rune(sequence) {
		char_idxs[char] = idx
	}
	return char_idxs
}

func calculateTotalDistance(sequence string, program string) int {
	charMap := generateCharacterIdxMap(sequence)
	distanceMap := make(map[[2]rune]int)
	totalDistance := 0

	runes := []rune(sequence)
	currentChar := runes[0]
	for _, nextChar := range program {
		runeCombo := [2]rune{currentChar, nextChar}
		distance, ok := distanceMap[runeCombo]
		if !ok {
			distance = calculateDistance(charMap, sequence, currentChar, nextChar)
			distanceMap[runeCombo] = distance
		}
		totalDistance += distance
		currentChar = nextChar
	}
	return totalDistance
}
