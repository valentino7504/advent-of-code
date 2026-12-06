package utils

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var isTest bool

func init() {
	flag.BoolVar(&isTest, "test", false, "use test input (test.txt)")
	flag.BoolVar(&isTest, "t", false, "shorthand for -test")
}

// ResolveInputFilename determines the input file based on flags.
func ResolveInputFilename() string {
	if !flag.Parsed() {
		flag.Parse()
	}

	if isTest {
		return "test.txt"
	}

	return "input.txt"
}

// ReadFile reads all lines from a given file path.
func ReadFile(filename string) ([]string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", filename, err)
	}

	trimmed := strings.TrimSpace(string(content))
	if trimmed == "" {
		return []string{}, nil
	}

	return strings.Split(trimmed, "\n"), nil
}

// ReadInput reads lines from the resolved input file (test.txt or input.txt based on -test/-t flags).
func ReadInput() []string {
	input, err := ReadFile(ResolveInputFilename())
	if err != nil {
		panic("unable to read input")
	}
	return input
}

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
