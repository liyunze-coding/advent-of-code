package main

import (
	"log"
	"strconv"
	"strings"
)

func stringsToGrid(h []string) [][]string {
	res := [][]string{}

	for _, s := range h {
		res = append(res, strings.Split(s, ""))
	}

	return res
}

func part2() int {
	content := readfile("input.txt")
	lines := splitLines(content)

	mathGrid := stringsToGrid(lines)
	res := 0
	tempNums := []int{}

	for x := len(mathGrid[0]) - 1; x >= 0; x-- {
		lastCharWasNum := false
		tempNum := 0
		for y := range mathGrid {
			character := mathGrid[y][x]

			switch character {
			case " ":
				lastCharWasNum = false
				if tempNum != 0 {
					tempNums = append(tempNums, tempNum)
					tempNum = 0
				}
			case "*":
				tempNums = append(tempNums, tempNum)
				lastCharWasNum = false
				res += mult(tempNums)
				tempNum = 0
				tempNums = []int{}
			case "+":
				tempNums = append(tempNums, tempNum)
				lastCharWasNum = false
				res += sum(tempNums)
				tempNum = 0
				tempNums = []int{}
			default:
				// probably a number
				num, err := strconv.Atoi(character)

				if err != nil {
					log.Fatal(err)
				}

				if lastCharWasNum {
					tempNum *= 10
					tempNum += num
				} else {
					tempNum = num
				}
				lastCharWasNum = true
			}
		}
	}

	return res
}
