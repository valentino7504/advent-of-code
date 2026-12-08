package main

import (
	"strings"

	"aoc2026/utils"
)

type PasswordParams struct {
	seed   string
	start  int
	length int
}

func getPasswordParams(lines []string) PasswordParams {
	splitLines := make([]string, 3)
	for i, line := range lines {
		splitLines[i] = strings.Split(line, ": ")[1]
	}
	return PasswordParams{
		seed:   splitLines[0],
		start:  utils.MustAtoi(splitLines[1]),
		length: utils.MustAtoi(splitLines[2]),
	}
}

func constructPassword(params PasswordParams) string {
	step := 0
	fullString := params.seed
	finalLength := params.start + params.length

	for len(fullString) < finalLength {
		charsToAppend := fullString[step : step+step+1]
		fullString = fullString + utils.ReverseString(charsToAppend)
		step++
	}

	return fullString[params.start-1 : params.start-1+params.length]
}

func getPasswordNaive(lines []string) string {
	params := getPasswordParams(lines)
	return constructPassword(params)
}
