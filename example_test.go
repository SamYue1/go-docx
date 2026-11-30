package docx_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/SamYue1/go-docx"
)

// Example mirrors the Quick Start block in README.md / README_zh.md.
// Keep the two in sync: this function is the compile-time check for that
// snippet, so a signature change breaks the build here instead of silently
// shipping a README that no longer compiles.
func Example() {
	dir, err := os.MkdirTemp("", "go-docx-example")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "dark-and-stormy.docx")

	doc := docx.NewDocument()
	p := doc.AddParagraph()
	p.AddRun("It was a dark and stormy night.")
	if err := doc.Save(path); err != nil {
		panic(err)
	}

	doc2, err := docx.OpenPath(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(doc2.Paragraphs()[0].Text())
	// Output: It was a dark and stormy night.
}

// ExampleOpen shows the io.ReaderAt entry point advertised alongside the
// path-based one in the README.
func ExampleOpen() {
	dir, err := os.MkdirTemp("", "go-docx-example")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "reader.docx")

	doc := docx.NewDocument()
	doc.AddParagraph().AddRun("via reader")
	if err := doc.Save(path); err != nil {
		panic(err)
	}

	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil {
		panic(err)
	}

	doc2, err := docx.Open(f, fi.Size())
	if err != nil {
		panic(err)
	}
	fmt.Println(doc2.Paragraphs()[0].Text())
	// Output: via reader
}
