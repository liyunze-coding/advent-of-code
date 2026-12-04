package main

import (
	"sort"
)

func part1() int {
	lines := splitLines(readfile("input.txt"))
	frequency := 1000

	// list of coords [x,y,z, id]
	coordsSlice := [][]int{}

	for id, c := range lines {
		coordinateWithId := append(lineToCoords(c), id)
		coordsSlice = append(coordsSlice, coordinateWithId)
	}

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

	for x := range frequency {
		dist := edges[x]

		a := dist[0]
		b := dist[1]

		parent = merge(parent, a, b)
	}

	sizes := []int{} // 0,0,0,0.. for length of parent

	for range parent {
		sizes = append(sizes, 0)
	}

	for box := range len(parent) {
		sizes[root(parent, box)]++
	}

	sort.Slice(sizes, func(i, j int) bool {
		return sizes[i] > sizes[j]
	})

	return mult(sizes[:3])
}
