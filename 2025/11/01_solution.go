package main

import "day_11/helpers"

func numPathsPart1(graph map[string][]string, start string, end string) int {
	if start == end {
		return 1
	}

	paths := []int{}

	for _, nextNode := range helpers.GraphGet(graph, start) {
		paths = append(paths, numPathsPart1(graph, nextNode, end))
	}

	return helpers.Sum(paths)
}

func part1() int {
	lines := splitLines(readfile("./text/input.txt"))

	youToOutMap := helpers.LinesToMap(lines)
	sum := numPathsPart1(youToOutMap, "you", "out")

	return sum
}
