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

func distance(coord1 []int, coord2 []int) int {
	x := math.Pow(float64(coord2[0]-coord1[0]), 2)
	y := math.Pow(float64(coord2[1]-coord1[1]), 2)
	z := math.Pow(float64(coord2[2]-coord1[2]), 2)

	return int(math.Sqrt(x + y + z))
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

func root(parent []int, x int) int {
	if parent[x] == x {
		return x
	}

	parent[x] = root(parent, parent[x])

	return parent[x]
}

func merge(parent []int, a int, b int) []int {
	parent[root(parent, a)] = root(parent, b)

	return parent
}

func mult(h []int) int {
	res := 1

	for _, x := range h {
		if x != 0 {
			res *= x
		}
	}

	return res
}

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}
