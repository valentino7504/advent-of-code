package main

import "math"

type Point struct {
	y int
	x int
}

func moveUp(point Point) Point {
	return Point{y: point.y - 1, x: point.x}
}

func moveDown(point Point) Point {
	return Point{y: point.y + 1, x: point.x}
}

func moveRight(point Point) Point {
	return Point{y: point.y, x: point.x + 1}
}

func moveLeft(point Point) Point {
	return Point{y: point.y, x: point.x - 1}
}

func isShelter(value byte) bool {
	return value == 'S'
}

func isCrystal(value byte) bool {
	return value == '#'
}

func isRobot(value byte) bool {
	return value == '@'
}

func getMatchingPoints(region []string, validate func(byte) bool) []Point {
	locations := make([]Point, 0)
	for i := range region {
		for j := range region[i] {
			if validate(region[i][j]) {
				locations = append(locations, Point{y: i, x: j})
			}
		}
	}
	return locations
}

func bfs(region []string, robot Point, shelter Point) int {
	d := 0
	queue := []Point{robot}
	seen := make(map[Point]bool)
	seen[robot] = true

	for len(queue) > 0 {
		levelLength := len(queue)
		for range levelLength {
			curr := queue[0]
			queue = queue[1:]
			if curr == shelter {
				return d
			}
			for _, mov := range []func(Point) Point{moveUp, moveDown, moveLeft, moveRight} {
				newPoint := mov(curr)
				if newPoint.x < 0 ||
					newPoint.y < 0 ||
					newPoint.y >= len(region) ||
					newPoint.x >= len(region[newPoint.y]) ||
					isCrystal(region[newPoint.y][newPoint.x]) {
					continue
				}
				if !seen[newPoint] {
					seen[newPoint] = true
					queue = append(queue, newPoint)
				}
			}
		}
		d++
	}

	return -1
}

func getDists(region []string) [][]int {
	robots := getMatchingPoints(region, isRobot)
	shelters := getMatchingPoints(region, isShelter)
	dists := make([][]int, len(robots))

	for i, robot := range robots {
		dists[i] = make([]int, len(shelters))
		for j, shelter := range shelters {
			dists[i][j] = bfs(region, robot, shelter)
		}
	}
	return dists
}

func calculateMinDistance(dists [][]int, robot int, taken map[int]bool, total int, best *int) {
	if total >= *best {
		return
	}
	if robot >= len(dists) {
		if total < *best {
			*best = total
		}
		return
	}
	for i := range dists[robot] {
		if taken[i] || dists[robot][i] == -1 {
			continue
		}
		taken[i] = true
		calculateMinDistance(dists, robot+1, taken, total+dists[robot][i], best)
		taken[i] = false
	}
}

func getMinDistanceForRegion(region []string) int {
	maxInt := math.MaxInt
	best := &maxInt
	taken := make(map[int]bool)
	calculateMinDistance(getDists(region), 0, taken, 0, best)
	return *best
}

func getMultiplierForRegions(regions [][]string) int {
	mul := 1
	for _, region := range regions {
		mul *= getMinDistanceForRegion(region)
	}
	return mul
}
