package main

type point struct {
	row    int
	column int
}

func isOutOfBounds(rowLength int, gridHeight int, p point) bool {
	if p.column < 0 || p.row < 0 {
		return true
	}
	if p.row >= gridHeight || p.column >= rowLength {
		return true
	}
	return false
}

func countRotatedSquares(grid []string) int {
	noSquares := 0
	if len(grid) < 1 {
		return 0
	}
	rowL := len(grid[0])
	gridH := len(grid)

	for i, line := range grid {
		for j, char := range line {
			if char != '#' {
				continue
			}
			for a := 1; j+a < rowL && i+a < gridH; a++ {
				for b := 0; ; b++ {
					c2 := point{row: i + b, column: j + a}
					c3 := point{row: c2.row + a, column: c2.column - b}
					c4 := point{row: i + a, column: j - b}
					if isOutOfBounds(rowL, gridH, c2) ||
						isOutOfBounds(rowL, gridH, c3) ||
						isOutOfBounds(rowL, gridH, c4) {
						break
					}
					if grid[c2.row][c2.column] != '#' ||
						grid[c3.row][c3.column] != '#' ||
						grid[c4.row][c4.column] != '#' {
						continue
					}
					noSquares++
				}
			}
		}
	}
	return noSquares
}
