package main

import (
	"log"
	"strconv"
	"strings"
)

// func distanceCoords(coords []int) int {
// 	// x1, y1, x2, y2 := coords
// 	x1 := coords[0]
// 	y1 := coords[1]
// 	x2 := coords[2]
// 	y2 := coords[3]

// 	return distance(x1, y1, x2, y2)
// }

type Edge struct {
	x1, y1, x2, y2 int64
}

func StringToInt64(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 64)

	if err != nil {
		log.Fatal(err)
	}

	return i
}

func abs64(i int64) int64 {
	if i < 0 {
		return i * -1
	}
	return i
}

func part2() int64 {
	var result int64 = 0
	lines := splitLines(readfile("input.txt"))

	redTiles := make([][]int64, 0)
	edges := make([]Edge, 0)

	firstParts := strings.Split(lines[0], ",")
	lastParts := strings.Split(lines[len(lines)-1], ",")

	var initX, initY = StringToInt64(firstParts[0]), StringToInt64(firstParts[1])
	var lastX, lastY = StringToInt64(lastParts[0]), StringToInt64(lastParts[1])

	for fromIdx := 0; fromIdx < len(lines)-1; fromIdx++ {
		fromParts := strings.Split(lines[fromIdx], ",")
		toParts := strings.Split(lines[fromIdx+1], ",")

		fX := StringToInt64(fromParts[0])
		fY := StringToInt64(fromParts[1])
		tX := StringToInt64(toParts[0])
		tY := StringToInt64(toParts[1])

		edges = append(edges, Edge{fX, fY, tX, tY})
		redTiles = append(redTiles, []int64{fX, fY}, []int64{tX, tY})
	}

	edges = append(edges, Edge{initX, initY, lastX, lastY})

	var intersections = func(minX, minY, maxX, maxY int64) bool {
		for _, inter := range edges {
			iMinX, iMaxX := sortTwo(inter.x1, inter.x2)
			iMinY, iMaxY := sortTwo(inter.y1, inter.y2)

			if minX < iMaxX && maxX > iMinX && minY < iMaxY && maxY > iMinY {
				return true
			}
		}
		return false
	}

	manhattanDistance := func(a, b []int64) int64 {
		return abs64(a[0]-b[0]) + abs64(a[1]-b[1])
	}

	for fTIdx := 0; fTIdx < len(redTiles)-1; fTIdx++ {
		for tTIdx := fTIdx; tTIdx < len(redTiles); tTIdx++ {
			fromTile := redTiles[fTIdx]
			toTile := redTiles[tTIdx]

			minX, maxX := sortTwo(fromTile[0], toTile[0])
			minY, maxY := sortTwo(fromTile[1], toTile[1])

			manhattanDistance := manhattanDistance(fromTile, toTile)

			if manhattanDistance*manhattanDistance > result {
				if !intersections(minX, minY, maxX, maxY) {
					areaResult := area64(fromTile[0], fromTile[1], toTile[0], toTile[1])

					if areaResult > result {
						result = areaResult
					}
				}
			}
		}
	}

	return result
}
