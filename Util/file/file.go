package file

import (
	"fmt"
	"os"
	"strings"
)

func MustOpen(filePath string) *os.File {
	f, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Failed to open file: %s, Error: %s", filePath, err.Error())
		panic(err)
	}
	return f
}

// MustReadLines reads and closes the file, panicking on an open or read error.
func MustReadLines(filePath string) []string {
	contents, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	var lines []string
	for line := range strings.Lines(string(contents)) {
		line = strings.TrimSuffix(line, "\n")
		lines = append(lines, strings.TrimSuffix(line, "\r"))
	}
	return lines
}
