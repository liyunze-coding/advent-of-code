package main

import (
	"strings"
)

func processDashedLine(line string, maxSlice *[]int, maxMinMap map[int]int) {
	// split - between range
	idRangeMin, idRangeMax := processRangeString(line)

	// add to heap and hashmap
	pushSorted(maxSlice, idRangeMax)
	addKV(maxMinMap, idRangeMax, idRangeMin)
}

func processRanges(freshIdMaxToMin *[]int, rangeMap map[int]int) int {
	res := 0
	maxRanges := *freshIdMaxToMin
	currentMax := maxRanges[0]
	currentMin := rangeMap[currentMax]
	rangeLen := len(maxRanges)

	// IF MAX ARE EQUAL, TAKE LOWER MIN -- NEVERMIND NOT POSSIBLE ANYMORE
	// IF MAX BELOW BUT MIN IS HIGHER OR EQUAL THAN CURRENT MIN, IGNORE
	// IF MAX BELOW AND MIN LOWER THAN CURRENT MIN:
	// MAX ABOVE THE CURRENT MIN: overlapped
	// MAX BELOW CURRENT MIN: count previous overlapped, move on to next
	for i := 1; i < rangeLen; i++ {

		tempMax := maxRanges[i]
		tempMin := rangeMap[tempMax]

		if currentMax > tempMax && tempMin < currentMin {
			if tempMax >= currentMin {
				// overlap
				currentMin = tempMin
			} else {
				// process previous overlap
				// fmt.Println("else", currentMax, currentMin)
				res += currentMax - currentMin + 1

				// reassign
				currentMax = tempMax
				currentMin = tempMin
			}
		}
	}

	// fmt.Println("last", currentMax, currentMin)
	res += currentMax - currentMin + 1

	return res
}

func part2() int {
	content := readfile("input.txt")
	contentLines := splitLines(content)

	// data structures
	freshIdMaxToMin := &[]int{}
	rangeMap := map[int]int{}
	res := 0

	for _, line := range contentLines {
		if strings.Contains(line, "-") {
			processDashedLine(line, freshIdMaxToMin, rangeMap)
			// continue to next line
			continue
		}

		// finished processing dashed lines
		if line == "" {
			// process the ranges
			res = processRanges(freshIdMaxToMin, rangeMap)
			break
		}
	}

	return res
}
