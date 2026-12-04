package main

import (
	"fmt"
	"iter"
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

func splitLines(s string) iter.Seq[string] {
	return strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}
