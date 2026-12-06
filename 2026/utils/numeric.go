package utils

import "strconv"

// MustAtoi provides a convenient way to convert strings to integers and just errors
// out if it fails which is fine for me in aoc
func MustAtoi(s string) int {
	x, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return x
}

// Sum adds up any array of values - integers or floats
func Sum[T int | int64 | float64](xs []T) T {
	var total T = 0
	for _, x := range xs {
		total += x
	}
	return total
}
