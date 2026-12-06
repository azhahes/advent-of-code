package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/template"
	"time"
)

type TemplateData struct {
	Day string
}

// must be "02", "03", "10", ...
func padDay(day string) string {
	if len(day) == 1 {
		return "0" + day
	}
	return day
}

func renderTemplate(tmplFile string, data TemplateData) []byte {
	tmpl, err := template.ParseFiles(tmplFile)
	if err != nil {
		log.Fatalf("Template parse error: %v", err)
	}

	var contents bytes.Buffer
	if err := tmpl.Execute(&contents, data); err != nil {
		log.Fatalf("Template execute error: %v", err)
	}
	return contents.Bytes()
}

func writeNewFile(path string, contents []byte, mode os.FileMode) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		log.Fatalf("Cannot create file: %v", err)
	}

	_, writeErr := f.Write(contents)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		log.Fatalf("Cannot write %s: %v", path, err)
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: go run generate.go <day-number>")
	}

	day := padDay(os.Args[1])
	yearDir := fmt.Sprintf("%d", time.Now().Year())
	dayDir := filepath.Join(yearDir, "day"+day)
	data := TemplateData{Day: day}
	solution := renderTemplate("tmpl/day.go.tmpl", data)
	tests := renderTemplate("tmpl/day_test.go.tmpl", data)

	if err := os.MkdirAll(yearDir, os.ModePerm); err != nil {
		log.Fatalf("Cannot create year directory: %v", err)
	}
	if err := os.Mkdir(dayDir, os.ModePerm); err != nil {
		if errors.Is(err, os.ErrExist) {
			log.Fatalf("Cannot start day: %s already exists", dayDir)
		}
		log.Fatalf("Cannot create day directory: %v", err)
	}

	writeNewFile(filepath.Join(dayDir, "day"+day+".go"), solution, 0o666)
	writeNewFile(filepath.Join(dayDir, "day"+day+"_test.go"), tests, 0o666)
	writeNewFile(filepath.Join(dayDir, "input.txt"), nil, 0o644)
	writeNewFile(filepath.Join(dayDir, "sample-input.txt"), nil, 0o644)

	fmt.Printf("Generated files for day %s 🎉\n", day)
}
