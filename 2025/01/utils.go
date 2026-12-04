package main

import (
	"fmt"
	"os"
	"time"
)

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}

func readfile(filename string) string {
	data, err := os.ReadFile(filename)

	if err != nil {
		panic(err)
	}

	return string(data)
}
