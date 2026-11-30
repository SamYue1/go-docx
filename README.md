# go-docx

**English** | [简体中文](README_zh.md)

> A Go library for reading and writing Microsoft Word 2007+ (`.docx`, OOXML) — a complete rewrite of [python-docx](https://github.com/python-openxml/python-docx) from Python.

[![Go Reference](https://pkg.go.dev/badge/github.com/SamYue1/go-docx.svg)](https://pkg.go.dev/github.com/SamYue1/go-docx)
[![Go Report Card](https://goreportcard.com/badge/github.com/SamYue1/go-docx)](https://goreportcard.com/report/github.com/SamYue1/go-docx)
[![build](https://img.shields.io/badge/build-go%20test-brightgreen)](#tests)

`go-docx` is a Go-language equivalent rewrite of [python-docx](https://github.com/python-openxml/python-docx) (v1.2.0): it preserves the original project's **full public API capabilities and `.docx` round-trip fidelity**, while replacing runtime dependencies (`lxml`, Pillow, etc.) with Go's **existing** libraries (stdlib first), and migrating tests and documentation alongside. See [`docs/REFACTORING.md`](docs/REFACTORING.md) for the full refactoring rationale.

> **Repository**: `https://github.com/SamYue1/go-docx`.
> **Upstream**: `https://github.com/python-openxml/python-docx`.

## Status

Usable, and under active development. All 67 upstream Gherkin files are reused verbatim and the full acceptance suite passes — 650 scenarios / 1856 steps, ~71% statement coverage including the BDD run. Public API is stable: 93 exported symbols, unchanged since v1.0.0. See [`CHANGELOG.md`](CHANGELOG.md) for what landed in each release, and [`docs/REFACTORING.md`](docs/REFACTORING.md) §9 for the remaining phases.

## Features (target: feature parity with python-docx)

- Open/save `.docx` (with built-in default template), supporting both paths and `io.Reader`/`io.Writer`
- Paragraphs and Runs: text, bold/italic/superscript/subscript, font, color, alignment, indentation, spacing, breaks
- Tables: add/delete rows and columns, merge cells, style, alignment, row height rules
- Sections: page size/orientation, margins, section breaks
- Headers and footers: first page / odd & even pages
- Styles: paragraph/character/table styles, latent styles
- Hyperlinks: address, text, runs, breaks
- Images: embedded images, size and DPI adaptation (PNG/JPEG/GIF/BMP/TIFF)
- Comments: add, author, initials, `Comment.text`, range marks
- Core properties, document settings, numbering part

See [`docs/REFACTORING.md`](docs/REFACTORING.md) §5 for the full feature mapping (all 67 acceptance `.feature` files preserved).

## Installation

```bash
go get github.com/SamYue1/go-docx
```

Requires Go 1.26+ (the oldest Go line still receiving security fixes as of 1.27; CI builds with the version declared in `go.mod`).

## Quick Start

The Go counterpart to the python-docx README example:

```go
package main

import (
	"fmt"

	"github.com/SamYue1/go-docx"
)

func main() {
	doc := docx.NewDocument()
	p := doc.AddParagraph()
	p.AddRun("It was a dark and stormy night.")
	if err := doc.Save("dark-and-stormy.docx"); err != nil {
		panic(err)
	}

	doc2, err := docx.OpenPath("dark-and-stormy.docx")
	if err != nil {
		panic(err)
	}
	fmt.Println(doc2.Paragraphs()[0].Text())
	// It was a dark and stormy night.
}
```

To read from an already-open file handle instead, use `docx.Open(r io.ReaderAt, size int64)`:

```go
f, err := os.Open("dark-and-stormy.docx")
if err != nil {
	panic(err)
}
defer f.Close()
fi, _ := f.Stat()
doc2, err := docx.Open(f, fi.Size())
```

This example is compiled as a test — see `example_test.go` — so it stays accurate.

## Tests

This library uses **test-driven development (TDD)** to drive the refactoring, with Go-idiomatic style:

- **Unit tests**: `testing` + `github.com/stretchr/testify/assert`, naming follows the original project's BDD style (`it_`/`and_`/`but_` as subtest names), table-driven preferred.
- **Acceptance tests**: `github.com/cucumber/godog`, reusing the original python-docx 67 Gherkin `.feature` files as-is, with steps rewritten in Go.
- **Discipline**: every change follows red → green → refactor; all three must be green before commit.

```bash
make check                    # vet + unit + acceptance + lint
```

Or the individual steps:

```bash
go vet ./...
go test ./...                                     # Unit tests
go test ./test/features/                          # Acceptance tests (all 650 scenarios)
go test ./test/features/ -coverpkg=./... -cover   # Coverage including BDD (~71%)
golangci-lint run ./...
```

See [`docs/REFACTORING.md`](docs/REFACTORING.md) §6 for details (TDD workflow and Go test style conventions).

## Architecture

Preserves python-docx's two-layer architecture: the low-level OpenXML layer (DOM + declarative content model, corresponding to the original `xmlchemy`) and the high-level user-facing object layer; intermediate layers are scoped with `internal/`, and the public API is re-exported through the root `docx` package. See [`docs/REFACTORING.md`](docs/REFACTORING.md) §3 for package structure and mapping.

## Documentation

The refactoring plan and design documentation live in [`docs/REFACTORING.md`](docs/REFACTORING.md) (Chinese translation: [`docs/REFACTORING_zh.md`](docs/REFACTORING_zh.md)). API reference is generated by `go doc` from source comments. Upstream Sphinx/rst docs have not been fully migrated yet — see `docs/REFACTORING.md` §7.

## Contributing

Submit via TDD: `make check` must pass (vet, unit tests, the 650-scenario acceptance suite, and golangci-lint). CI runs the same gates on every push — see `.github/workflows/test.yml`.

## License

MIT, same as upstream [python-docx](https://github.com/python-openxml/python-docx). [`LICENSE`](LICENSE) retains both the upstream copyright (Steve Canny, 2013) and this project's, as MIT requires for derived work.

## Acknowledgements

`go-docx` builds on years of work by Steve Canny and the [python-openxml/python-docx](https://github.com/python-openxml/python-docx) maintainers. This repository is a Go-language refactoring and equivalent rebuild, with gratitude.
