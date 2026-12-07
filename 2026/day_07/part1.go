package main

import (
	"strings"

	"aoc2026/utils"
)

type Point struct {
	x int
	y int
}

func initializeWithXY(predicate string) *Point {
	splitRightSide := strings.Split(predicate[3:], ",")
	return &Point{x: utils.MustAtoi(splitRightSide[0]), y: utils.MustAtoi(splitRightSide[1])}
}

func initializeBetween(predicate string, knownPoints map[string]*Point) *Point {
	splitPredicate := strings.Split(predicate[8:], " and ")
	point1, ok := knownPoints[splitPredicate[0]]
	if !ok {
		return nil
	}
	point2, ok := knownPoints[splitPredicate[1]]
	if !ok {
		return nil
	}
	newPoint := Point{x: (point1.x + point2.x) / 2, y: (point1.y + point2.y) / 2}
	return &newPoint
}

func initializeFrom(predicate string, knownPoints map[string]*Point) *Point {
	splitPredicate := strings.Split(predicate, " from ")
	pointId := splitPredicate[1]
	fromPoint, ok := knownPoints[pointId]
	if !ok {
		return nil
	}
	diffs := strings.Split(splitPredicate[0], ",")
	dx := utils.MustAtoi(diffs[0])
	dy := utils.MustAtoi(diffs[1])
	return &Point{x: fromPoint.x + dx, y: fromPoint.y + dy}
}

func extractPoints(lines []string, knownPoints map[string]*Point) bool {
	added := false
	for _, line := range lines {
		var newPoint *Point
		splitLineIs := strings.Split(line, " is ")
		pointId := splitLineIs[0]
		if _, ok := knownPoints[pointId]; ok {
			continue
		}
		rightSide := splitLineIs[1]
		if strings.HasPrefix(rightSide, "at") {
			newPoint = initializeWithXY(rightSide)
		} else if strings.HasPrefix(rightSide, "between") {
			newPoint = initializeBetween(rightSide, knownPoints)
		} else if strings.Contains(rightSide, "from") {
			newPoint = initializeFrom(rightSide, knownPoints)
		}
		if newPoint != nil {
			knownPoints[pointId] = newPoint
			added = true
		}
	}
	return added
}

// shovel seems to  always be findable anyway so i can safely use an infinite loop
func findShovel(lines []string) *Point {
	knownPoints := make(map[string]*Point)

	for {
		progressed := extractPoints(lines, knownPoints)
		if shovel, ok := knownPoints["SHOVEL"]; ok {
			return shovel
		}
		if !progressed {
			return nil
		}
	}
}
