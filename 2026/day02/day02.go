package day02

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/azhahes/advent-of-code/util/file"
)

var waypointIndex = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func readProgram(filePath string) string {
	lines := file.MustReadLines(filePath)
	if len(lines) == 0 {
		return ""
	}
	for _, color := range lines[0] {
		if _, ok := waypointIndex[color]; !ok {
			panic(fmt.Errorf("invalid waypoint color %q in %s", color, filePath))
		}
	}
	return lines[0]
}

func Part1(filePath string) int {
	line := readProgram(filePath)
	res := 0
	prev := 0
	for _, v := range line {
		if waypointIndex[v] > prev {
			res += waypointIndex[v] - prev
		} else {
			res += ((6 - prev) + waypointIndex[v])
		}
		prev = waypointIndex[v]
	}
	return res
}

func Part2(filePath string) int {
	line := readProgram(filePath)
	cycleLength := len(waypointIndex)
	smallestNonRed := cycleLength
	for _, color := range line {
		index := waypointIndex[color]
		if index > 0 && index < smallestNonRed {
			smallestNonRed = index
		}
	}

	// With a non-red waypoint, the best order wraps on all but one move and
	// ends at the lowest non-red index. With only red waypoints, every move wraps.
	return len(line)*cycleLength - (cycleLength - smallestNonRed)
}

// Part2Sorted computes the same maximum distance by sorting the waypoints.
func Part2Sorted(filePath string) int {
	line := readProgram(filePath)
	priority := map[rune]int{
		'r': 6,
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
		if waypointIndex[v] > prev {
			res += waypointIndex[v] - prev
		} else {
			res += ((6 - prev) + waypointIndex[v])
		}
		prev = waypointIndex[v]
	}
	return res
}
