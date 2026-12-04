package main

import (
	"fmt"
	"strconv"
	"strings"
)

func processNonDashLine(line string, h *[]int, rangeMap map[int]int, debug bool) bool {
	// process integer
	n, err := strconv.Atoi(line)

	if err != nil {
		return false
	}

	if debug {
		fmt.Printf("\nChecking number: %d\n", n)
	}

	for _, rangeMax := range *h {
		if n <= rangeMax {
			rangeMin := rangeMap[rangeMax]
			if debug {
				fmt.Printf("Checking if %d is between %d and %d: ", n, rangeMin, rangeMax)
			}

			if rangeMin <= n {
				if debug {
					fmt.Printf("true\n%d is fresh\n", n)
				}
				return true
			}

			if debug {
				fmt.Printf("false\n")
			}
		} else {
			if debug {
				fmt.Printf("%d is spoiled\n", n)
			}
			return false
		}
	}

	if debug {
		fmt.Printf("%d is spoiled\n", n)
	}
	return false
}

func part1() int {
	content := readfile("input.txt")
	contentLines := splitLines(content)

	// data structures
	freshIdMaxToMin := &[]int{}
	freshIdMaxMinMap := map[int]int{}

	res := 0

	for _, line := range contentLines {
		if strings.Contains(line, "-") {
			processDashedLine(line, freshIdMaxToMin, freshIdMaxMinMap)
			// continue to next line
			continue
		}

		if processNonDashLine(line, freshIdMaxToMin, freshIdMaxMinMap, false) {
			res++
		}
	}

	return res
}
