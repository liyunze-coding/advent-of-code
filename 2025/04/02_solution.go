package main

func part2() int {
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
	removedCount := -1

	// LOOP OVER EACH GRID ELEMENT
	for removedCount != 0 {
		removedCountTemp, newGrid := processGrid(grid, gridWidth, gridHeight)
		grid = newGrid
		res += removedCountTemp
		removedCount = removedCountTemp
	}

	return res
}
