package main

import (
	"strconv"
	"strings"
)

type Row1 struct {
	buttons [][]int
	lights  []bool
}

func getInfoPart1(s string) Row1 {
	info := strings.Split(s, " ")

	rawLights := info[0]
	rawButtons := info[1 : len(info)-1]
	// rawJoltage := info[len(info)-1]

	// process lights
	lightCharacters := rawLights[1 : len(rawLights)-1]
	lights := make([]bool, len(lightCharacters))

	for i, c := range lightCharacters {
		if c == '#' {
			lights[i] = true // assign indices of lights
		}
	}

	// process buttons

	buttons := [][]int{}

	for _, b := range rawButtons {
		tempButtons := strings.Split(b[1:len(b)-1], ",")
		tempIntButtons := []int{}

		for _, t := range tempButtons {
			intButton, err := strconv.Atoi(t)

			if err != nil {
				panic(err)
			}

			tempIntButtons = append(tempIntButtons, intButton)
		}

		buttons = append(buttons, tempIntButtons)
	}

	return Row1{
		lights:  lights,
		buttons: buttons,
	}
}

func checkBoolsEqual(bool1 []bool, bool2 []bool) bool {
	for x := range len(bool1) {
		if bool1[x] != bool2[x] {
			return false
		}
	}
	return true
}

func parseButtons(requirements []bool, buttons [][]int, lights []bool, index int, depth int) int {
	if depth > 100 { // in case of overflows
		return -1
	}

	for i := index; i < len(buttons); i++ {
		lights2 := make([]bool, len(lights))
		copy(lights2, lights)

		for _, light := range buttons[i] {
			lights2[light] = !lights2[light]
		}

		if checkBoolsEqual(lights2, requirements) {
			return depth
		}
	}

	minimum := 0

	for i := index; i < len(buttons); i++ {
		lights2 := make([]bool, len(lights))
		copy(lights2, lights)

		for _, light := range buttons[i] {
			lights2[light] = !lights2[light]
		}

		result := parseButtons(requirements, buttons, lights2, i+1, depth+1)
		if minimum == 0 || (result > 0 && result < minimum) {
			minimum = result
		}
	}

	return minimum
}

func processLinePart1(s string) int {
	rowInfo := getInfoPart1(s)

	lights := make([]bool, len(rowInfo.lights))

	for i := range len(rowInfo.lights) {
		lights[i] = false
	}

	return parseButtons(rowInfo.lights, rowInfo.buttons, lights, 0, 1)

}

func part1() int {
	content := splitLines(readfile("input.txt"))

	res := 0
	for _, line := range content {
		res += processLinePart1(line)
	}

	return res
}
