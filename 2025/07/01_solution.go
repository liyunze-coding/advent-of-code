package main

import (
	"slices"
)

func part1() int {
	grid := linesToGrid(splitLines(readfile("input.txt")))

	// x coords of beams
	beams := []int{}

	// find x of S
	for x, character := range grid[0] {
		if character == "S" {
			beams = append(beams, x)
			break
		}
	}

	res := 0

	numOfRows := len(grid)
	numOfCols := len(grid[0])

	// beams
	for y := 1; y < numOfRows; y++ {
		tempBeams := []int{}
		for _, beamX := range beams {
			switch grid[y][beamX] {
			case ".":
				if !slices.Contains(tempBeams, beamX) {
					tempBeams = append(tempBeams, beamX)
				}

			case "^":
				res++
				// remove element from slice
				// split left
				if beamX > 0 && !slices.Contains(tempBeams, beamX-1) {
					tempBeams = append(tempBeams, beamX-1)
				}

				// split right
				if beamX+1 < numOfCols && !slices.Contains(tempBeams, beamX+1) {
					tempBeams = append(tempBeams, min(numOfCols, beamX+1))
				}
			}
		}
		beams = tempBeams
	}

	return res
}
