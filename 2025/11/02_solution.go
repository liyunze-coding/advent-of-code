package main

import (
	"day_11/helpers"
	"maps"
	"sort"
	"strings"
)

// Convert seen set to a cache key
func seenToKey(seen map[string]bool) string {
	if len(seen) == 0 {
		return ""
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func NumPaths(node string, seen map[string]bool, end string, graph map[string][]string, middleSet map[string]bool, cache map[string]map[string]int) int {
	// Check cache
	seenKey := seenToKey(seen)
	if nodeCache, ok := cache[node]; ok {
		if result, ok := nodeCache[seenKey]; ok {
			return result
		}
	}

	var result int
	if node == end {
		if len(seen) == len(middleSet) {
			allMatch := true
			for k := range middleSet {
				if !seen[k] {
					allMatch = false
					break
				}
			}
			if allMatch {
				result = 1
			} else {
				result = 0
			}
		} else {
			result = 0
		}
	} else {
		newSeen := make(map[string]bool, len(seen)+1)
		maps.Copy(newSeen, seen)

		if middleSet[node] {
			newSeen[node] = true
		}

		total := 0
		for _, nextNode := range helpers.GraphGet(graph, node) {
			total += NumPaths(nextNode, newSeen, end, graph, middleSet, cache)
		}
		result = total
	}

	// Store in cache
	if cache[node] == nil {
		cache[node] = make(map[string]int)
	}
	cache[node][seenKey] = result

	return result
}

func numPathsPart2(graph map[string][]string, start string, end string, middleEl []string) int {
	middleSet := map[string]bool{}

	for _, i := range middleEl {
		middleSet[i] = true
	}

	cache := make(map[string]map[string]int)
	return NumPaths(start, map[string]bool{}, end, graph, middleSet, cache)
}

func part2() int {
	lines := splitLines(readfile("./text/input.txt"))

	youToOutMap := helpers.LinesToMap(lines)
	sum := numPathsPart2(youToOutMap, "svr", "out", []string{"dac", "fft"})

	return sum
}
