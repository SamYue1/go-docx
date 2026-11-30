# go-docx Development Guide

Go rewrite of `python-docx` (v1.2.0). WIP, but the acceptance suite is green: all 650 godog scenarios / 1856 steps pass against the 67 reused upstream `.feature` files.

## Dependencies

Two external test-only deps (`go.mod`): `cucumber/godog`, `stretchr/testify`. **Zero runtime deps.**

## Quick Commands

```bash
go vet ./...                     # must pass before commit
go test ./...                    # unit tests (all packages)
go test ./test/features/         # BDD acceptance tests (godog, 67 .feature files)
go test ./test/features/ -coverpkg=./... -cover   # real coverage incl. BDD (~71%)
```

`make check` runs vet + unit + acceptance + lint in one shot. CI (`.github/workflows/test.yml`) runs the same gates on every push; `golangci-lint` config is `.golangci.yml`.

## Key Architecture

```
docx.go              # public API — type aliases re-exporting internal types
internal/dml/        # DrawingML types (color format, etc.)
internal/oxml/       # low-level XML: dom/, ns/, xmodel/ (declarative registry),
                     #   comments/, coreprops/, document/, drawing/, numbering/,
                     #   parser/, section/, settings/, shape/, styles/, stypes/,
                     #   table/, text/
internal/opc/        # OPC zip package read/write
internal/odoc/       # Document open/save/paragraphs/tables/sections
internal/otext/      # Paragraph/Run/Font/ParagraphFormat/Hyperlink/TabStops
internal/otable/     # Table/Row/Cell/Column
internal/osect/      # Section/HeaderFooter
internal/parts/      # DocumentPart/StylesPart/…
internal/styles/     # Styles/Style/LatentStyles/LatentStyle
internal/shared/     # Length/Inches/Pt/Cm/Emu/Twips/RGBColor
internal/image/      # DPI extraction from PNG/JPEG headers
internal/enums/      # iota enumerations
internal/tpl/        # default.docx (go:embed)
internal/testutil/   # test data helpers
```

Cross-package dep direction: `public → internal → oxml/opc`. No circular deps.

## Testing Conventions

- Subtests named `it_*` / `and_*` / `but_*` per python-docx BDD style.
- `internal/*` tests use in-package access; root `docx` tests use `docx_test` (external).
- Test files live beside source; acceptance step defs in `test/features/steps/steps.go`.
- testdata `.docx` files in `test/features/steps/test_files/`.

## Step Definitions

All BDD step implementations are in the single file `test/features/steps/steps.go` (~7000 lines, growing). Step patterns and feature files follow the upstream python-docx Gherkin spec. When adding a new step:
1. Add Go code to the relevant `internal/` package (e.g., Font property → `internal/otext/font.go`)
2. Wire the step in `steps.go` with `ctx.Step(pattern, handler)`
3. The step handler extracts state from `s.document` / `s.paragraph` / `s.run` etc. (see `featureSuite` struct)

## Common Gotchas

- **`getRelOfType` returns nil, not panic**: OPC relationship lookup (e.g., for styles, core-properties) returns nil if not found. Callers must check nil before dereferencing.
- **All internal types have nil-receiver guards**: `Table`, `Run`, `Section`, `Paragraph`, `Font`, `ParagraphFormat`, etc. Methods check `t == nil || t.field == nil` before accessing inner fields.
- **LatentStyle uses `*bool` (tri-state)**, not plain bool: `nil` = unset, `&true`/`&false` = on/off.
- **`ParagraphFormat.KeepNext`/`KeepTogether`/`PageBreakBefore`/`WidowControl`** use `*bool` tri-state, not bool.
- **TabStops** exist as `internal/otext/tabstops.go` with `AddTabStop`/`ClearAll`/`Get`/`Remove`/`Len` methods.
- **Hyperlink.Address()** requires relationships to be loaded from the OPC package; it returns empty string if the external relationship is not resolved.
- **DPI not available from stdlib** `image/*` decoders — hand-parsed in `internal/image/`.
- **~130 CT_ classes** (XML element proxies in `internal/oxml/`) added incrementally on demand — not auto-generated.

## Project Status

All numbers below are measured, not aspirational:

| Metric | Count |
|--------|-------|
| `go build` / `go vet` | clean |
| Unit test packages | 20 pass, 0 fail |
| BDD feature files | 67 (byte-identical to upstream) |
| BDD scenarios declared | 239 (115 Scenario + 124 Scenario Outline) |
| BDD scenarios executed | 650 (godog expands Outline example rows) |
| BDD steps executed | 1856, all pass |
| Coverage (BDD, `-coverpkg=./...`) | ~71% |
| Runtime dependencies | 0 |
| Go files | 121 in `internal/` (incl. tests), 126 total |

If docs conflict with executable source, trust the executable source.
