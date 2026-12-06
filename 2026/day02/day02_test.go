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
			result := Part2(tc.filePath)

			if result != tc.expected {
				t.Errorf("Failed %s: got %d, want %d", tc.name, result, tc.expected)
			}
		})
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
