package main

import (
	"log"
	"strconv"
	"strings"
)

func part2() int {
	content := readfile("input.txt")
	position := 50
	zeros := 0

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")

	for i := range lines {
		word := lines[i]

		if word == "" {
			break
		}

		direction := word[0:1] // L or R
		distance, err := strconv.Atoi(word[1:])

		if err != nil {
			log.Fatal(err)
		}

		// TURN THE DIAL
		switch direction {
		case "L":
			beforePosition := position
			position = position - distance

			for position < 0 {
				position += 100
				zeros++
			}

			if beforePosition == 0 {
				zeros--
			}

			if position == 0 {
				zeros++
			}
		case "R":
			position = position + distance

			for position >= 100 {
				position -= 100
				zeros++
			}
		}
	}

	return zeros
}
