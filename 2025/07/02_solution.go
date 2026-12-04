package main

import (
	"maps"
	"slices"
)

func sumOfMap(h map[int]int) int {
	res := 0

	for v := range maps.Values(h) {
		res += v
	}

	return res
}

func part2() int {
	grid := linesToGrid(splitLines(readfile("input.txt")))

	// x coords of beams
	beams := []int{}
	beamMap := map[int]int{}

	// find x of S
	for x, character := range grid[0] {
		if character == "S" {
			beams = append(beams, x)
			beamMap[x] = 1
			break
		}
	}

	res := 0

	numOfRows := len(grid)
	numOfCols := len(grid[0])

	// beams
	for y := 1; y < numOfRows; y++ {
		tempBeams := []int{}
		tempBeamMap := map[int]int{}
		for _, beamX := range beams {
			switch grid[y][beamX] {
			case ".":
				if !slices.Contains(tempBeams, beamX) {
					tempBeams = append(tempBeams, beamX)
				}
				beamValue, ok := beamMap[beamX]

				if ok {
					tempBeamMap[beamX] += beamValue
				} else {
					tempBeamMap[beamX] = beamValue
				}

			case "^":
				res++
				// remove element from slice
				// split left
				if beamX > 0 {
					if !slices.Contains(tempBeams, beamX-1) {
						tempBeams = append(tempBeams, beamX-1)
					}

					beamValue := beamMap[beamX]

					_, ok := tempBeamMap[beamX-1]

					if ok {
						tempBeamMap[beamX-1] += beamValue
					} else {
						tempBeamMap[beamX-1] = beamValue
					}
				}

				// split right
				if beamX+1 < numOfCols && !slices.Contains(tempBeams, beamX+1) {
					tempBeams = append(tempBeams, min(numOfCols, beamX+1))

					beamValue := beamMap[beamX]

					_, ok := tempBeamMap[beamX+1]

					if ok {
						tempBeamMap[beamX+1] += beamValue
					} else {
						tempBeamMap[beamX+1] = beamValue
					}
				}
			}
		}
		beams = tempBeams
		beamMap = tempBeamMap
	}

	// get sum

	return sumOfMap(beamMap)
}
