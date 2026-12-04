package main

import (
	"fmt"
	"os"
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

func mult(nums []int) int {
	x := 1

	for _, num := range nums {
		x *= num
	}

	return x
}

func sum(nums []int) int {
	x := 0

	for _, num := range nums {
		x += num
	}

	return x
}

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}
