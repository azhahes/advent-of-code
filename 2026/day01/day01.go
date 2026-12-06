package day01

import (
	"cmp"
	"maps"
	"slices"

	"github.com/azhahes/advent-of-code/util/file"
	"github.com/azhahes/advent-of-code/util/parse"
)

func countIDs(filePath string) map[string]int {
	dict := make(map[string]int)
	for _, line := range file.MustReadLines(filePath) {
		dict[line]++
	}
	return dict
}

func Part1(filePath string) int {
	dict := countIDs(filePath)
	sortedKeys := slices.SortedFunc(maps.Keys(dict), func(a, b string) int {
		return cmp.Compare(dict[b], dict[a])
	})
	res := 1
	for i := range 3 {
		val := parse.MustToInt(sortedKeys[i])
		res *= val
	}
	return res
}

func Part2(filePath string) int {
	dict := countIDs(filePath)
	sortedKeys := slices.SortedFunc(maps.Keys(dict), func(a, b string) int {
		return cmp.Compare(dict[a], dict[b])
	})
	res := 1
	for i := range 3 {
		val := parse.MustToInt(sortedKeys[i])
		res *= val
	}
	return res
}
