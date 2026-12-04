package main

import (
	"fmt"
	"time"
)

func timeIt(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("%s took: %v\n", name, time.Since(start))
	}
}
