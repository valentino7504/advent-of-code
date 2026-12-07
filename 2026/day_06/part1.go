package main

import (
	"math"
	"strings"

	"aoc2026/utils"
)

type GraphNode struct {
	id         int
	neighbours map[int]bool
}

type Graph map[int]*GraphNode

func buildGraph(lines []string) Graph {
	existingNodes := make(Graph)
	for _, line := range lines {
		split := strings.Split(line, "-")
		left := utils.MustAtoi(split[0])
		node, ok := existingNodes[left]
		if !ok {
			node = &GraphNode{id: left}
			node.neighbours = make(map[int]bool)
			existingNodes[left] = node
		}
		for strVal := range strings.SplitSeq(split[1], ",") {
			neighbour := utils.MustAtoi(strVal)
			neighbourNode, ok := existingNodes[neighbour]
			if !ok {
				neighbourNode = &GraphNode{id: neighbour}
				neighbourNode.neighbours = make(map[int]bool)
				existingNodes[neighbour] = neighbourNode
			}
			node.neighbours[neighbour] = true
			neighbourNode.neighbours[left] = true
		}
	}
	return existingNodes
}

func (n *GraphNode) getEccentricity(graph Graph) int {
	queue := []*GraphNode{n}
	seen := make(map[int]bool)
	seen[n.id] = true
	maxDistance := 0

	for len(queue) > 0 {
		levelSize := len(queue)
		for range levelSize {
			curr := queue[0]
			queue = queue[1:]
			for neighbourId := range curr.neighbours {
				if !seen[neighbourId] {
					queue = append(queue, graph[neighbourId])
					seen[neighbourId] = true
				}
			}
		}
		if len(queue) > 0 {
			maxDistance++
		}
	}
	return maxDistance
}

func getMinEccentricityNode(graph Graph) int {
	minEccentricity := math.MaxInt
	bestId := -1

	for _, node := range graph {
		eccentricity := node.getEccentricity(graph)
		if eccentricity < minEccentricity {
			minEccentricity = eccentricity
			bestId = node.id
		}
	}
	return bestId
}
