package main

import (
	"sort"
)

func sortPairKey(coords []int) int {
	// x1, y1, x2, y2 := coords
	x1 := coords[0]
	y1 := coords[1]
	x2 := coords[2]
	y2 := coords[3]

	return distance(x1, y1, x2, y2)
}

func part1() int {
	lines := splitLines(readfile("input.txt"))

	// list of coords [x,y,z, id]
	boxes := [][]int{}

	for _, c := range lines {
		boxes = append(boxes, lineToCoords(c))
	}

	// fmt.Println(boxes)

	pairs := [][]int{}

	// pair up
	for x1 := 0; x1 < len(boxes)-1; x1++ {
		for x2 := x1 + 1; x2 < len(boxes); x2++ {
			pair := []int{boxes[x1][0], boxes[x1][1], boxes[x2][0], boxes[x2][1]}

			pairs = append(pairs, pair)
		}
	}

	// fmt.Println(pairs)

	sort.Slice(pairs, func(i, j int) bool {
		return sortPairKey(pairs[i]) > sortPairKey(pairs[j])
	})

	// fmt.Println(pairs)

	largestArea := -1

	for _, pair := range pairs[:len(pairs)/2] {
		totalArea := area(pair[0], pair[1], pair[2], pair[3])
		// fmt.Println(pair, totalArea)

		if totalArea > largestArea {
			largestArea = totalArea
		}
	}

	return largestArea
}
