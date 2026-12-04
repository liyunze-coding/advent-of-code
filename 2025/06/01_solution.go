package main

import (
	"regexp"
	"strconv"
	"strings"
)

func whitespaceToArray(h []string) [][]string {
	r, _ := regexp.Compile(`\s+`)

	// r.ReplaceAllString(lines[0], " ")
	res := [][]string{}

	for _, l := range h {
		singleWhiteSpace := r.ReplaceAllString(l, " ")
		trimmedString := strings.Trim(singleWhiteSpace, " ")
		splitted := strings.Split(trimmedString, " ")

		res = append(res, splitted)
	}

	return res
}

func part1() int {
	content := readfile("input.txt")
	lines := splitLines(content)

	cleanLines := whitespaceToArray(lines)
	res := 0

	for x := 0; x < len(cleanLines[0]); x++ {
		tempNums := []int{}
		for y := range cleanLines {
			// fmt.Println(cleanLines[y][x])
			character := cleanLines[y][x]
			num, err := strconv.Atoi(character)

			if err != nil {
				switch character {
				case "*":
					res += mult(tempNums)
				case "+":
					res += sum(tempNums)
				}
				continue
			}

			tempNums = append(tempNums, num)
		}
	}

	return res
}
