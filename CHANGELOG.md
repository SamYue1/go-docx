# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims
to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This library is a Go rewrite of [python-docx](https://github.com/python-openxml/python-docx)
(v1.2.0) and tracks the same public API surface.

## [Unreleased]

## [1.1.0] - 2026-11-30

### Changed

- **Go 1.26 is now required** (was 1.21). Go 1.21 left support when 1.23
  shipped; the module has no dependencies and no importers, so there was
  nothing to protect by pinning it low. Modules built with Go < 1.26 will
  refuse to load this version. Verified that 1.21 and 1.26 produce identical
  results across the acceptance suite.
- Adopted modern Go syntax throughout: `range` over int, `any` in place of
  `interface{}`, builtin `min`/`max`, and `new(expr)`.

### Performance

- `Paragraph.Text()` over a 500-run paragraph is 4.9x faster (670µs → 138µs)
  with 67% fewer allocations (12001 → 4011). `ClarkTag` and `ns.Qn` built
  their namespace labels with `fmt.Sprintf` on every node visit; they now
  concatenate, and `Qn` memoises its results. Text assembly in
  `Paragraph`/`Run`/`Hyperlink`/`Cell`/`Comment` uses `strings.Builder`.

### Fixed

- Relationship API no longer panics on a wrong concrete type. `RelateTo`,
  `AddRelationship` and `LoadRel` took an `interface{}` target and relied on
  type assertions; they are split into typed variants
  (`RelateToPart`/`RelateToExt`, `AddPartRelationship`/`AddExtRelationship`,
  `LoadPartRel`/`LoadExtRel`), and `TargetPart`/`TargetPartname` return an
  `ok` flag instead of panicking. All of this is internal to the module.
- The README quick start did not compile: `AddParagraph` takes no string
  argument, `docx.Open` needs `(io.ReaderAt, int64)`, and `Paragraphs` is a
  method. Both snippets are now covered by `example_test.go`, so a future
  signature change breaks the build rather than the documentation.

### Internal

- Added CI (GitHub Actions): `vet`, unit tests, the godog acceptance suite,
  coverage, and `golangci-lint`.
- Added `make check` to run every gate in one shot.
- Filled the `internal/opc/parts` test gap (0% → 100% statement coverage).
- Removed a leftover `test/features/environment.py` from the Python era.

## [1.0.0] - 2026-07-25

Initial release. A Go-language equivalent rewrite of python-docx v1.2.0,
preserving its public API capabilities and `.docx` round-trip fidelity, with
zero runtime dependencies.

- Open/save `.docx`, with a built-in default template
- Paragraphs and runs: text, bold/italic, font, colour, alignment,
  indentation, spacing, breaks
- Tables: rows and columns, cell merge, styles, row-height rules
- Sections: page size, orientation, margins, section breaks
- Headers and footers, including first-page and odd/even variants
- Styles: paragraph, character and table styles, latent styles
- Hyperlinks, embedded images with DPI adaptation
- Comments, core properties, document settings, numbering part
- All 67 upstream Gherkin `.feature` files reused verbatim, with the steps
  rewritten in Go

[Unreleased]: https://github.com/SamYue1/go-docx/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/SamYue1/go-docx/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/SamYue1/go-docx/releases/tag/v1.0.0
