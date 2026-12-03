package main

func countSquares(grid []string) int {
	noSquares := 0

	for i, line := range grid {
		for j, char := range line {
			if char != '#' {
				continue
			}
			for x := 1; x < len(grid)-i && x < len(line)-j; x++ {
				if grid[x+i][j] == '#' && line[j+x] == '#' && grid[i+x][j+x] == '#' {
					noSquares++
				}
			}
		}
	}
	return noSquares
}
