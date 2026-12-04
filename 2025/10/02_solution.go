package main

import (
	"strconv"
	"strings"
)

type Row2 struct {
	buttons [][]int
	joltage []int
}

func getInfoPart2(s string) Row2 {
	info := strings.Split(s, " ")

	rawButtons := info[1 : len(info)-1]
	rawJoltage := info[len(info)-1]

	// process buttons
	buttons := [][]int{}

	for _, b := range rawButtons {
		tempButtons := strings.SplitSeq(b[1:len(b)-1], ",")
		tempIntButtons := []int{}

		for t := range tempButtons {
			intButton, err := strconv.Atoi(t)

			if err != nil {
				panic(err)
			}

			tempIntButtons = append(tempIntButtons, intButton)
		}

		buttons = append(buttons, tempIntButtons)
	}

	// process joltage
	joltage := []int{}

	for j := range strings.SplitSeq(rawJoltage[1:len(rawJoltage)-1], ",") {
		intJ, err := strconv.Atoi(j)

		if err != nil {
			panic(err)
		}

		joltage = append(joltage, intJ)
	}

	return Row2{
		buttons: buttons,
		joltage: joltage,
	}
}

func buttonsToMatrix(buttons [][]int, joltage []int) [][]int {
	matrix := make([][]int, len(joltage))

	for i := range len(joltage) {
		row := make([]int, len(buttons))
		for j := range len(buttons) {
			row[j] = 0
		}

		matrix[i] = row
	}

	for k, button := range buttons {
		for _, index := range button {
			matrix[index][k] = 1
		}
	}

	return matrix
}

func processLinePart2(s string) int {
	rowInfo := getInfoPart2(s)
	matrix := buttonsToMatrix(rowInfo.buttons, rowInfo.joltage)
	bestSolution := solveMinimumPresses(matrix, rowInfo.joltage)

	return bestSolution.total
}

func part2() int {
	content := splitLines(readfile("input.txt"))

	res := 0
	for _, line := range content {
		res += processLinePart2(line)
	}

	return res
}
