package main

func sumLessThanFiveDigits(microwave string) int {
	buttons := extractButtons(microwave)
	reachable := make(map[int]bool)

	prevArray := []int{0}

	for len(prevArray) > 0 {
		newArray := make([]int, 0)
		for _, prevRes := range prevArray {
			for _, btn := range buttons {
				newVal := press(btn, prevRes)
				if !reachable[newVal] && newVal <= 9999 {
					reachable[newVal] = true
					newArray = append(newArray, newVal)
				}
			}
		}
		prevArray = newArray
	}

	total := 0
	for val := range reachable {
		total += val
	}
	return total
}
