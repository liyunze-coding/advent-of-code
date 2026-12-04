package main

func part1() int {
	content := readfile("input.txt")
	contentLines := splitLines(content)

	// FILE CONTENT TO GRID OF CHAR STRINGS
	grid := [][]rune{}

	gridWidth := -1
	gridHeight := len(contentLines)

	for _, line := range contentLines {
		gridLine := []rune{}
		for _, char := range line {
			gridLine = append(gridLine, char)
		}
		grid = append(grid, gridLine)

		// length of row
		if gridWidth == -1 {
			gridWidth = len(gridLine)
		}
	}

	res := 0

	// LOOP OVER EACH GRID ELEMENT
	for y, row := range grid {
		for x, char := range row {
			if char == '@' && checkAdjacent(grid, x, y, gridWidth, gridHeight) {
				res++
			}
		}
	}

	return res
}
