package main

import (
	"regexp"

	"aoc2026/utils"
)

type Operation int

const (
	INVALID Operation = iota
	ADDITION
	SUBTRACTION
)

type Expression struct {
	operand          int
	operation        Operation
	condition        string
	conditionalValue int
}

var r = regexp.MustCompile(`^acc = (?:acc \+ (-?\d+)|(-?\d+) - acc)(?: if acc ([<>]) (-?\d+))?$`)

func getExpression(line string) Expression {
	args := r.FindStringSubmatch(line)
	if len(args) < 5 {
		panic("this is not an expression")
	}
	var expression Expression
	if args[1] != "" {
		expression.operation = ADDITION
		expression.operand = utils.MustAtoi(args[1])
	} else {
		expression.operation = SUBTRACTION
		expression.operand = utils.MustAtoi(args[2])
	}
	if args[3] != "" {
		expression.condition = args[3]
		expression.conditionalValue = utils.MustAtoi(args[4])
	}
	return expression
}

func checkCondition(acc int, expression Expression) bool {
	switch expression.condition {
	case "<":
		return acc < expression.conditionalValue
	case ">":
		return acc > expression.conditionalValue
	default:
		return true
	}
}

func applyExpression(acc int, expression Expression) int {
	if !checkCondition(acc, expression) {
		return acc
	}
	switch expression.operation {
	case SUBTRACTION:
		return expression.operand - acc
	case ADDITION:
		return acc + expression.operand
	default:
		return acc
	}
}

func calculateTotal(pi int, lines []string) int {
	acc := pi
	for _, line := range lines {
		expression := getExpression(line)
		acc = applyExpression(acc, expression)
	}
	return acc
}
