package day02

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	testCases := []struct {
		name     string
		filePath string
		expected int
	}{
		{
			name:     "Sample input",
			filePath: "sample-input.txt",
			expected: 16,
		},
		{
			name:     "Actual input",
			filePath: "input.txt",
			expected: 3492,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Part1(tc.filePath)

			if result != tc.expected {
				t.Errorf("Failed %s: got %d, want %d", tc.name, result, tc.expected)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	testCases := []struct {
		name     string
		filePath string
		expected int
	}{
		{
			name:     "Sample input",
			filePath: "sample-input.txt",
			expected: 32,
		},
		{
			name:     "Actual input",
			filePath: "input.txt",
			expected: 5749,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart2(t, tc.filePath, tc.expected)
		})
	}
}

func checkPart2(t *testing.T, path string, want int) {
	t.Helper()
	if got := Part2(path); got != want {
		t.Errorf("Part2 = %d, want %d", got, want)
	}
	if got := Part2Sorted(path); got != want {
		t.Errorf("Part2Sorted = %d, want %d", got, want)
	}
}

func TestPart1ReadsLongProgram(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	const moves = 64 * 1024
	if err := os.WriteFile(path, []byte(strings.Repeat("r", moves)+"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got, want := Part1(path), moves*6; got != want {
		t.Errorf("Part1 = %d, want %d", got, want)
	}
}

func TestPart2EdgeCases(t *testing.T) {
	cases := []struct {
		name    string
		program string
		want    int
	}{
		{name: "empty program", program: "", want: 0},
		{name: "all red", program: "rrr\n", want: 18},
		{name: "single non-red waypoint", program: "v\n", want: 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.txt")
			if err := os.WriteFile(path, []byte(tc.program), 0o644); err != nil {
				t.Fatal(err)
			}
			checkPart2(t, path, tc.want)
		})
	}
}

func TestPartsRejectInvalidWaypoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("rx\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	parts := []struct {
		name  string
		solve func(string) int
	}{
		{name: "Part1", solve: Part1},
		{name: "Part2", solve: Part2},
		{name: "Part2Sorted", solve: Part2Sorted},
	}
	for _, part := range parts {
		t.Run(part.name, func(t *testing.T) {
			defer func() {
				message := fmt.Sprint(recover())
				if !strings.Contains(message, "invalid waypoint color 'x'") || !strings.Contains(message, path) {
					t.Errorf("panic = %s, want invalid color and input path", message)
				}
			}()
			part.solve(path)
		})
	}
}

func BenchmarkPart2(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Part2("input.txt")
	}
}

func BenchmarkPart2Sorted(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Part2Sorted("input.txt")
	}
}
