# Go syntax progress

This report answers “how much of Go can the current compiler reach?” separately
from test statement coverage. The baseline is the Go 1.23 language
specification. The project keeps a versioned denominator of 87 declaration,
type, expression, and statement capability families.

This catalog uses the Go 1.23 common language baseline; toolchain compatibility
is separately verified with Go 1.23, 1.26, and 1.27. It is a secondary breadth
diagnostic. OnsenTamago's compatibility registry is the primary implementation roadmap; see
[onsentamago-alignment.md](onsentamago-alignment.md).

Go does not define an official numeric compatibility denominator. The 87-row
catalog is therefore a project metric, not a Go project certification. Rows are
kept at comparable language-family granularity: individual arithmetic operator
spellings do not each count as much as the entire interface or channel family.
The test suite fixes the denominator at 87, rejects duplicate or unclassified
rows, and verifies the category totals so the percentage cannot improve merely
by silently deleting an unsupported row.

## Latest result

Date: 2026-09-07

| Go 1.23 capability family | Supported | Partial | Unsupported | Total | Implemented reach |
| --- | ---: | ---: | ---: | ---: | ---: |
| Declarations | 2 | 7 | 2 | 11 | 81.8% |
| Types | 5 | 6 | 6 | 17 | 64.7% |
| Expressions | 12 | 17 | 6 | 35 | 82.9% |
| Statements | 10 | 8 | 6 | 24 | 75.0% |
| **Overall** | **29** | **38** | **20** | **87** | **77.0%** |

“Implemented reach” is `(supported + partial) / total`, currently
`(29 + 38) / 87 = 77.0%`. Fully supported families alone are
`29 / 87 = 33.3%`.

The KIR/Direct-C++ increment adds a backend-neutral lowering and two KIR
emitters; it does not newly accept a Go syntax family. The evidence-backed
syntax totals therefore remain unchanged.
For progress on those newer output paths, use the separate
[KIR Go/C++ planned-capability checklists](backend-progress.md). Their versioned
goals and denominators must not replace or be averaged with this legacy
Go-to-Nim catalog. `go run -buildvcs=false ./tools/coverage-report -progress-only`
prints all three summaries without running the coverage workloads.

- **Supported** means the current documented profile accepts the capability
  family and has accepted-feature fixture evidence.
- **Partial** means a useful, explicitly bounded subset is implemented. For
  example, slices currently mean P1 byte slices, maps use scalar or fixed-array
  keys with scalar values, and imports mean checked same-module imports.
- **Unsupported** means the family is rejected rather than approximately
  translated. Current examples include generics, interfaces, non-array
  composite literals, type switches, `defer`, goroutines, channels, and
  `select`.

This metric does not give partial rows fractional credit. Both counts are
always shown so readers can choose the conservative fully-supported percentage
or the broader implemented-reach percentage without an arbitrary weighting.

## Evidence and reproduction

Run from the project root:

```sh
go run ./tools/coverage-report
go run ./tools/coverage-report -format=json
```

The Markdown output prints the overall progress. The JSON output contains all
87 capability IDs, statuses, category assignments, and exact scope notes. The
versioned catalog is maintained in
[`tools/coverage-report/syntax_progress.go`](../tools/coverage-report/syntax_progress.go).

The 87-family progress is only the breadth indicator. A construct is not
promoted to the accepted P0/P1 profile solely by changing its catalog status:
it also needs its source-to-Nim mapping, positive and boundary fixtures,
independent oracle, generated-Nim equality, and applicable memory-safety gates.
Those narrower but stronger results are reported in
[go-coverage.md](go-coverage.md) and
[verification-results.md](verification-results.md).
