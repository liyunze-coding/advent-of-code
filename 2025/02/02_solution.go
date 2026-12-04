package main

import (
	"strconv"
	"strings"
)

func part2() int {
	content := readfile("input.txt")

	idSum := 0

	ids := strings.SplitSeq(content, ",")

	// split each element from id1-id2 to {id1 id2}
	for idRange := range ids {
		numString := strings.Split(idRange, "-")
		num1Int, err := strconv.Atoi(numString[0])

		if err != nil {
			panic(err)
		}

		num2Int, err := strconv.Atoi(numString[1])

		if err != nil {
			panic(err)
		}

		// WE HAVE FIRST NUMBER AND SECOND NUMBER.
		// DO A FOR LOOP BETWEEN THEM AND CHECK IF FIRST HALF == SECOND HALF
		for i := num1Int; i <= num2Int; i++ {
			iStr := strconv.Itoa(i)

			if hasRepeat(iStr) {
				idSum += i
			}
		}
	}

	return idSum
}
