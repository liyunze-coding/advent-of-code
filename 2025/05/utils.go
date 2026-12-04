package main

import (
	"fmt"
	"log"
	"os"
	"slices"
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

// check if ID falls below the MAX IDs
// check if unknown ID falls between in all the max IDs it matches

func processRangeString(s string) (int, int) {
	idRange := strings.Split(s, "-")

	idRangeMinString := idRange[0]
	idRangeMaxString := idRange[1]

	idRangeMin, err := strconv.Atoi(idRangeMinString)

	if err != nil {
		log.Fatal(err)
	}

	idRangeMax, err := strconv.Atoi(idRangeMaxString)

	if err != nil {
		log.Fatal(err)
	}

	return idRangeMin, idRangeMax
}

// push sorted from max to min
func pushSorted(h *[]int, n int) {
	if slices.Contains(*h, n) {
		return
	}
	for i, x := range *h {
		if n > x {
			*h = slices.Insert(*h, i, n)
			return
		}
	}

	*h = append(*h, n)
}

func addKV(m map[int]int, key int, value int) {
	mapValue, ok := m[key]

	if !ok {
		m[key] = value
	} else if mapValue > value {
		m[key] = value
	}
}

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}
