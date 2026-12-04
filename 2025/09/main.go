package main

import (
	"fmt"
)

func runPartOne() int {
	defer timeIt("Part 1")()

	return part1()
}

func runPartTwo() int64 {
	defer timeIt("Part 2")()

	return part2()
}

func main() {
	solution1 := runPartOne()
	solution2 := runPartTwo()

	fmt.Println("\nPart 1 solution:", solution1)
	fmt.Println("Part 2 solution:", solution2)
}
