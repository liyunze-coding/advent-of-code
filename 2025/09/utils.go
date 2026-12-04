package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func readfile(filename string) string {
	data, err := os.ReadFile(filename)

	if err != nil {
		panic(err)
	}

	return string(data)
}

func splitLines(s string) []string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")

	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return lines
}

func lineToCoords(s string) []int {
	coordString := strings.Split(s, ",")

	res := []int{}

	for _, c := range coordString {
		i, err := strconv.Atoi(c)

		if err != nil {
			log.Fatal(err)
		}

		res = append(res, i)
	}

	return res
}

func distance(x1, y1, x2, y2 int) int {
	x := math.Pow(float64(x2-x1), 2)
	y := math.Pow(float64(y2-y1), 2)

	return int(x + y)
}

func area(x1, y1, x2, y2 int) int {
	width := math.Abs(float64(x2-x1)) + 1
	height := math.Abs(float64(y2-y1)) + 1

	return int(width * height)
}

func area64(x1, y1, x2, y2 int64) int64 {
	width := math.Abs(float64(x2-x1)) + 1
	height := math.Abs(float64(y2-y1)) + 1

	return int64(width * height)
}

func sortTwo(a, b int64) (int64, int64) {
	if a < b {
		return a, b
	} else {
		return b, a
	}
}

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}
