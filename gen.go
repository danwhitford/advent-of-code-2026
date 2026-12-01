//go:build ignore

// gen.go renders day.go.tmpl into day1.go .. day12.go and
// day_test.go.tmpl into day1_test.go .. day12_test.go.
// Existing files are never overwritten, so solved days are safe.
// Run via `go generate` (see the directive in main.go).
package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"log"
	"os"
	"text/template"
)

const numDays = 12

var templates = map[string]string{
	"day.go.tmpl":      "day%d.go",
	"day_test.go.tmpl": "day%d_test.go",
}

func main() {
	for day := 1; day <= numDays; day++ {
		for tmplFile, nameFmt := range templates {
			render(tmplFile, fmt.Sprintf(nameFmt, day), day)
		}
	}
}

func render(tmplFile, name string, day int) {
	if _, err := os.Stat(name); err == nil {
		log.Printf("skip %s (exists)", name)
		return
	} else if !errors.Is(err, fs.ErrNotExist) {
		log.Fatal(err)
	}

	tmpl := template.Must(template.New(tmplFile).
		Funcs(template.FuncMap{"day_n": func() int { return day }}).
		ParseFiles(tmplFile))

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil); err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		log.Fatalf("%s: gofmt: %v", name, err)
	}
	if err := os.WriteFile(name, src, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", name)
}
