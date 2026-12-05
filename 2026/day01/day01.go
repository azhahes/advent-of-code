package day01

import (
	"bufio"
	"cmp"
	"maps"
	"slices"

	"github.com/azhahes/advent-of-code/util/file"
	"github.com/azhahes/advent-of-code/util/parse"
)

func Part1(filePath string) int {
	f := file.MustOpen(filePath)
	s := bufio.NewScanner(f)
	dict := make(map[string]int)
	for s.Scan() {
		line := s.Text()
		dict[line]++
		if s.Err() != nil {
			break
		}
	}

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
	f := file.MustOpen(filePath)
	s := bufio.NewScanner(f)
	dict := make(map[string]int)
	for s.Scan() {
		line := s.Text()
		dict[line]++
		if s.Err() != nil {
			break
		}
	}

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
