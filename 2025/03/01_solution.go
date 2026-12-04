package main

import (
	"log"
	"strconv"
	"strings"
)

func processLinePart1(line string) (int, int) {
	largestDigit := -1
	largestDigitIndex := -1

	stringSlice := strings.Split(line, "")

	stringSliceLen := len(stringSlice)

	// from last 2nd to 1st digit, find largest digit
	for i := stringSliceLen - 2; i >= 0; i-- {
		digit, err := strconv.Atoi(stringSlice[i])

		if err != nil {
			log.Fatal(err)
		}

		// if digits equal but more at the front, replace index
		if digit >= largestDigit {
			largestDigit = digit
			largestDigitIndex = i
		}
	}

	secondDigit := -1

	// from last digit to largest digit, find second
	for j := largestDigitIndex + 1; j < stringSliceLen; j++ {
		digit, err := strconv.Atoi(stringSlice[j])

		if err != nil {
			log.Fatal(err)
		}

		if digit >= secondDigit {
			secondDigit = digit
		}
	}

	return largestDigit, secondDigit
}

func part1() int {
	content := readfile("input.txt")

	lines := splitLines(content)

	totalJoltage := 0

	for line := range lines {
		num1, num2 := processLinePart1(line)

		if num1 != -1 {
			totalJoltage += num1*10 + num2
		}

	}

	return totalJoltage
}
