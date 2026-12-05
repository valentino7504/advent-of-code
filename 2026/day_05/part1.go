package main

import (
	"fmt"
	"strconv"
	"strings"
)

type ButtonType int

const (
	Invalid ButtonType = iota
	Append
	Multiply
	Divide
	Replace
	Oct
	Bksp
)

type Button struct {
	kind ButtonType
	a, b int
}

func mustAtoi(s string) int {
	a, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return a
}

func appendDigit(screen int, digit int) int {
	if screen == 0 {
		return digit
	}
	return screen*10 + digit
}

func multiply(screen int, factor int) int {
	return screen * factor
}

func divide(screen int, divisor int) int {
	return screen / divisor
}

func replaceDigit(screen int, oldDigit int, newDigit int) int {
	replacedVal := strings.ReplaceAll(
		strconv.Itoa(screen),
		strconv.Itoa(oldDigit),
		strconv.Itoa(newDigit),
	)
	intValue := mustAtoi(replacedVal)
	return intValue
}

func octal(screen int) int {
	intValue := mustAtoi(fmt.Sprintf("%o", screen))
	return intValue
}

func backspace(screen int) int {
	return screen / 10
}

func extractButtons(microwave string) []Button {
	btnStrs := strings.Fields(microwave)
	btnList := make([]Button, 0)
	for _, btn := range btnStrs {
		btnStr := strings.Trim(btn, "[]")
		var btn Button
		if btnStr == "oct" {
			btn = Button{kind: Oct}
		} else if btnStr == "bksp" {
			btn = Button{kind: Bksp}
		} else if strings.Contains(btnStr, "->") {
			digits := strings.Split(btnStr, "->")
			a := mustAtoi(digits[0])
			b := mustAtoi(digits[1])
			btn = Button{kind: Replace, a: a, b: b}
		} else if strings.HasPrefix(btnStr, "*") {
			a := mustAtoi(btnStr[1:])
			btn = Button{kind: Multiply, a: a}
		} else if strings.HasPrefix(btnStr, "/") {
			a := mustAtoi(btnStr[1:])
			btn = Button{kind: Divide, a: a}
		} else {
			a := mustAtoi(btnStr)
			btn = Button{kind: Append, a: a}
		}
		btnList = append(btnList, btn)
	}
	return btnList
}

func press(button Button, screen int) int {
	switch button.kind {
	case Oct:
		return octal(screen)
	case Bksp:
		return backspace(screen)
	case Replace:
		return replaceDigit(screen, button.a, button.b)
	case Multiply:
		return multiply(screen, button.a)
	case Divide:
		return divide(screen, button.a)
	case Append:
		return appendDigit(screen, button.a)
	}
	panic(fmt.Errorf("invalid button type: %d", button.kind))
}

func sumReachable(microwave string) int {
	buttons := extractButtons(microwave)
	reachable := make(map[int]bool)
	for _, btn1 := range buttons {
		screen := 0
		screen = press(btn1, screen)
		reachable[screen] = true
		btn1Screen := screen
		for _, btn2 := range buttons {
			screen = btn1Screen
			screen = press(btn2, screen)
			reachable[screen] = true
			btn2Screen := screen
			for _, btn3 := range buttons {
				screen = btn2Screen
				screen = press(btn3, screen)
				reachable[screen] = true
			}
		}
	}
	total := 0
	for val := range reachable {
		total += val
	}
	return total
}

func sumReachableVariable(microwave string, maxPresses int) int {
	buttons := extractButtons(microwave)
	reachable := make(map[int]bool)

	prevArray := []int{0}

	for range maxPresses {
		newArray := make([]int, 0)
		for _, prevRes := range prevArray {
			for _, btn := range buttons {
				newVal := press(btn, prevRes)
				if !reachable[newVal] {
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
