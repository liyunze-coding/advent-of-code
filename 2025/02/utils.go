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

func all(strings []string) bool {
	firstS := strings[0]

	for i, s := range strings {
		if i == 0 {
			continue
		}

		if firstS != s {
			return false
		}
	}

	return true
}

func stringToArray(s string, size int) []string {
	var res []string

	var j int
	for i := 0; i < len(s); i += size {
		j += size
		if j > len(s) {
			j = len(s)
		}

		res = append(res, s[i:j])
	}

	return res
}

func hasRepeat(s string) bool {
	for i := 1; i < len(s)/2+1; i++ {
		stringArray := stringToArray(s, i)

		if all(stringArray) {
			return true
		}
	}

	return false
}
