package day02

import (
	"bufio"
	"cmp"
	"slices"

	"github.com/azhahes/advent-of-code/util/file"
)

func Part1(filePath string) int {
	f := file.MustOpen(filePath)
	s := bufio.NewScanner(f)
	var line string
	if s.Scan() {
		line = s.Text()
	}
	dict := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	res := 0
	prev := 0
	for _, v := range line {
		if dict[v] > prev {
			res += dict[v] - prev
		} else {
			res += ((6 - prev) + dict[v])
		}
		prev = dict[v]
	}
	return res
}

func Part2(filePath string) int {
	f := file.MustOpen(filePath)
	s := bufio.NewScanner(f)
	var line string
	if s.Scan() {
		line = s.Text()
	}
	priority := map[rune]int{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	dict := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	chars := []rune(line)
	slices.SortFunc(chars, func(a, b rune) int {
		return cmp.Compare(priority[b], priority[a])
	})
	res := 0
	prev := 0
	for _, v := range chars {
		if dict[v] > prev {
			res += dict[v] - prev
		} else {
			res += ((6 - prev) + dict[v])
		}
		prev = dict[v]
	}
	return res
}
