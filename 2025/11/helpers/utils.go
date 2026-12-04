package helpers

import (
	"slices"
	"strings"
)

func LinesToMap(lines []string) map[string][]string {
	hashmap := map[string][]string{}

	for _, line := range lines {
		l := strings.Split(line, ":")

		key := l[0]

		// value
		trimmedValue := strings.Trim(l[1], " ")
		splitStrings := slices.Collect(strings.SplitSeq(trimmedValue, " "))

		hashmap[key] = splitStrings
	}

	return hashmap
}

func Sum(ints []int) int {
	i := 0

	for _, x := range ints {
		i += x
	}

	return i
}

func GraphGet(graph map[string][]string, keyname string) []string {
	i, ok := graph[keyname]

	if !ok {
		return []string{}
	}

	return i
}
