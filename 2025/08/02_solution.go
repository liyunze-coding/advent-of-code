package main

import (
	"sort"
)

func part2() int {
	lines := splitLines(readfile("input.txt"))

	// list of coords [x,y,z, id]
	coordsSlice := [][]int{}

	for id, c := range lines {
		coordinateWithId := append(lineToCoords(c), id)
		coordsSlice = append(coordsSlice, coordinateWithId)
	}

	// [x,y,z,id]
	// [distance, id1, id2]

	edges := [][]int{}

	for x1 := 0; x1 < len(coordsSlice)-1; x1++ {
		for x2 := x1 + 1; x2 < len(coordsSlice); x2++ {
			edges = append(edges, []int{x1, x2})
		}
	}

	// sort edges by distance
	sort.Slice(edges, func(i, j int) bool {
		return distance(coordsSlice[edges[i][0]], coordsSlice[edges[i][1]]) < distance(coordsSlice[edges[j][0]], coordsSlice[edges[j][1]])
	})

	parent := []int{}

	for i := range len(coordsSlice) {
		parent = append(parent, i)
	}

	circuits := len(coordsSlice)

	for _, dist := range edges {
		a := dist[0]
		b := dist[1]

		if root(parent, a) == root(parent, b) {
			continue
		}

		parent = merge(parent, a, b)
		circuits--

		if circuits == 1 {
			answer := coordsSlice[a][0] * coordsSlice[b][0]

			return answer
		}
	}

	// real answer will be returned in the loop
	return 0
}
