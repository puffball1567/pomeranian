# Go coverage evidence

This report separates four different claims that are often incorrectly
combined into one percentage:

1. handwritten Go workload statement coverage;
2. Go implementation statement coverage for the translator and ownership
   validator;
3. accepted-feature syntax evidence in the declared differential fixtures;
4. generated-Nim equality for the declared differential fixture set.

None of these percentages is presented as “percentage of the entire Go
language.” Go has no standard numeric denominator for language-semantic
compatibility, and this project intentionally accepts only the documented P0
and P1 profiles.

The separate Go 1.23 breadth metric is maintained in
[go-syntax-progress.md](go-syntax-progress.md). It currently reports 29 fully
supported, 38 partially supported, and 20 unsupported capability families out
of a fixed 87-family project denominator.
The primary product-alignment metric is the 82-contract OnsenTamago registry in
[onsentamago-alignment.md](onsentamago-alignment.md).
KIR output progress is separately tracked by the versioned planned-capability
checklists in [backend-progress.md](backend-progress.md). Go has 44 goals and
C++ 48, including their different target-specific commitments. The fast
`coverage-report -progress-only` mode reports these and the legacy 87-family
catalog without executing coverage workloads; normal Markdown/JSON coverage
reports also include the KIR summary. Named test references are not new pass
evidence, and the checklist rates are not whole Go/C++ language percentages.

## Latest result

Date: 2026-09-07

Differential report toolchains: `go1.23.5` and `go1.27.1` (identical counts)

| Fixture | Profile | Covered statements | Instrumented statements | Coverage |
| --- | --- | ---: | ---: | ---: |
| `p0_array_range` | P0 | 57 | 66 | 86.4% |
| `p0_core` | P0 | 50 | 51 | 98.0% |
| `p0_freestanding_core` | P0-freestanding | 15 | 18 | 83.3% |
| `p0_freestanding_direct_c` | P0-freestanding-direct-c | 6 | 6 | 100.0% |
| `p0_freestanding_direct_c_bool` | P0-freestanding-direct-c | 15 | 15 | 100.0% |
| `p0_freestanding_direct_c_if` | P0-freestanding-direct-c | 13 | 13 | 100.0% |
| `p0_freestanding_direct_c_locals` | P0-freestanding-direct-c | 5 | 5 | 100.0% |
| `p0_freestanding_direct_c_signed` | P0-freestanding-direct-c | 20 | 20 | 100.0% |
| `p0_import` | P0 | 13 | 13 | 100.0% |
| `p0_integer_string` | P0 | 33 | 33 | 100.0% |
| `p0_iota` | P0 | 11 | 11 | 100.0% |
| `p0_labeled_break` | P0 | 44 | 45 | 97.8% |
| `p0_labeled_continue` | P0 | 45 | 47 | 95.7% |
| `p0_minmax` | P0 | 20 | 23 | 87.0% |
| `p0_rune_literal` | P0 | 20 | 22 | 90.9% |
| `p0_scalars` | P0 | 98 | 104 | 94.2% |
| `p0_string_index` | P0 | 26 | 26 | 100.0% |
| `p0_string_len` | P0 | 21 | 21 | 100.0% |
| `p0_string_range` | P0 | 41 | 53 | 77.4% |
| `p0_string_slice` | P0 | 50 | 52 | 96.2% |
| `p0_switch` | P0 | 86 | 88 | 97.7% |
| `p1_abi` | P1 | 12 | 12 | 100.0% |
| `p1_array_conversion` | P1 | 33 | 39 | 84.6% |
| `p1_array_range` | P1 | 20 | 23 | 87.0% |
| `p1_byte_slice_string` | P1 | 53 | 53 | 100.0% |
| `p1_bytes` | P1 | 45 | 50 | 90.0% |
| `p1_handle` | P1 | 19 | 20 | 95.0% |
| `p1_integer_enum` | P1 | 45 | 45 | 100.0% |
| `p1_map` | P1 | 71 | 78 | 91.0% |
| `p1_named_collections` | P1 | 46 | 53 | 86.8% |
| `p1_rune_slice_string` | P1 | 47 | 52 | 90.4% |
| `p1_slice_append` | P1 | 56 | 56 | 100.0% |
| `p1_slice_append_spread` | P1 | 74 | 91 | 81.3% |
| `p1_slice_append_string` | P1 | 49 | 49 | 100.0% |
| `p1_slice_copy` | P1 | 89 | 101 | 88.1% |
| `p1_slice_full` | P1 | 70 | 70 | 100.0% |
| `p1_slice_literal` | P1 | 36 | 36 | 100.0% |
| `p1_slice_range` | P1 | 63 | 70 | 90.0% |
| `p1_tree` | P1 | 18 | 20 | 90.0% |
| **AST-statement aggregate** | P0 + freestanding + P1 | **1535** | **1650** | **93.0%** |

The P0 plus freestanding subtotal is `689/732 = 94.1%`. The P1 subtotal is
`846/918 = 92.2%`. The combined percentage is calculated from the combined
statement counts (`1535 / 1650`), not by averaging package percentages.

The versioned accepted-feature catalog contains 86 P0/P1 syntax capability
groups. All **86/86 = 100.0%** are observed in at least one declared
differential fixture: 9 declaration, 11 type, 23 statement, and 43 expression
groups. The coverage-report JSON output records the exact fixture evidence for
every catalog entry. The test suite fixes the denominator at 86 and fails if a
declared entry has no fixture evidence. This is 100% of the project's accepted
P0/P1 catalog, not 100% of the complete Go language. Catalog observation shows
that accepted syntax is present in a differential workload; the new
string-spread row is backed by raw-byte, invalid-UTF-8, capacity, growth,
nil/empty, defined-type, and evaluation-order cases. The rune-literal row is
backed by ASCII, escaped, non-ASCII, maximum-scalar, defined-type, and constant-
expression cases. Go statement
coverage and the end-to-end equality gate separately establish execution and
observable-result evidence.

The `iota` row covers sequential values, omitted expression-list repetition,
blank identifiers, shifts, multiple names, accepted defined integer types, and
reset to zero in a new constant declaration. Values are resolved by Go type
checking and emitted as exact typed constants; the generated Nim contains no
runtime `iota` dependency.

The labeled-control rows cover breaking an outer `for`, fixed-array `range`, or
expression `switch` and continuing an outer `for` or fixed-array `range` from a
nested control-flow construct. Label references are resolved through Go's
checked label objects and mapped to separate generated Nim break and
per-iteration targets. The labeled-continue fixture distinguishes the outer
`for` post statement, the next outer range element, and an incorrect inner-loop
continue. `goto` and labels on other statements retain explicit rejection.

The integer-to-string row covers fixed-width signed/unsigned and defined
integers, ASCII/NUL and two/three/four-byte UTF-8, invalid scalar replacement,
constant folding, and exactly-once source evaluation. Its Go oracle alone uses
`-vet=off`, because Go's `stringintconv` check deliberately warns about this
valid one-code-point conversion when decimal formatting may have been intended.
The byte-slice-to-string row covers visible-range copying, backing-store
isolation after conversion, nil and empty slices, invalid UTF-8 bytes, local
defined source/target types, and exactly-once source evaluation.
The rune-slice-to-string row additionally covers valid and replacement rune
encoding, NUL, visible-range copying, mutation isolation, nil/empty values,
local defined types, and exactly-once evaluation.
The fixed-width integer-enum workload mirrors OnsenTamago's generated Go shape:
named `int8`, `int16`, and `uint16` types plus typed constants. It covers signed
and unsigned boundaries, explicit and automatically advanced values as emitted
constants, conversions, switches, map keys, ordering, and value-receiver
methods. A same-module dependency additionally gates imported enum-shaped
types, typed constants, explicit conversions, functions, value methods, and
map keys. Machine-width defaults, generics, pointer methods, external modules,
and the broader linked-module matrix remain outside this evidence.

The translator, ownership, and KIR implementation reached
`5712/6470 = 88.3%` Go AST-statement coverage on the K2h tree with Go 1.23.5.
The denominator contains
production statements in `./internal/compiler`, `./internal/ownership`, and
`./kir`;
test files, `testdata`, structural blocks/clauses, and empty statements are not
part of the denominator. Coverage blocks emitted by the three test binaries are merged by
source range, and a statement is covered when its source position is inside an
executed block from any binary. `CaseClause` and `CommClause` are excluded
because Go's coverage profile has no independently executable range for those
AST structural nodes; their body statements remain counted. A regression test
pins that rule.

KIR's hosted owned-scalar gate additionally compares 788 runtime inputs through
independent handwritten Go, generated Go, and generated C++. These inputs test
the ownership backend, not new Go source-syntax families: they are not added to
the 39-fixture workload denominator or the 87-family syntax numerator. Native
cleanup and rejection evidence is recorded separately in
[verification-results.md](verification-results.md).
The branch-return increment adds a separate 292-input source-to-KIR differential
matrix and a second 788-input owned-return workload. These also remain outside
the fixed Go-to-Nim workload and syntax denominators. KIR shape-level progress
is recorded in [kir-support-matrix.md](kir-support-matrix.md), without claiming
that an initial lowering rule completes the whole language feature.
The subsequent else-if increment has a separate 438-input source-to-KIR Go/C++
matrix plus structural normalization and rejection checks. It does not alter
the fixed Go-to-Nim fixture or syntax denominators either.
The lexical-scope increment adds a 584-input source initializer/shadowing matrix
and a third 788-input owned-storage workload. These likewise remain separate:
they neither increase the 87-family Go-to-Nim numerator nor establish a KIR
language-completeness percentage.
The integer-update increment adds 10,504 source-to-KIR Go/C++ comparisons
(101 inputs × eight integer types × 13 update operators) and separate invalid
arithmetic failure checks. This exposed and fixed C++ integer-promotion UB in
16-bit multiplication. These are KIR-specific tests, not additions to the
fixed Go-to-Nim syntax or fixture denominators.
The subsequent source-preparation split adds nine artifact-parity cases and
shared-audit rejection tests, with separate preparation benchmarks. It changes
the Direct-C++ build path, not source-language syntax support or generated
runtime logic. The existing differential matrices are rerun through that path.
The simultaneous-assignment increment adds 1,296 inputs (81 values × 16 paths),
including bool and all eight fixed-width integer types. Handwritten Go, KIR Go,
KIR C++, and the retained Go-to-Nim path agree. The source-preparation parity
set now contains ten fixtures. This remains separate from the fixed 39-fixture
workload, 87-family Go-to-Nim syntax, and 82-item upstream-contract denominators;
it is not a claim of complete Go assignment support or an integrated
KIR -> Go -> Nim -> C backend.
The following local-declaration increment adds 810 inputs (81 values × 10
selectors), seven normalization pairs, and a retained-Nim blank-declaration fix.
Preparation parity now covers eleven fixtures. These tests remain outside the
fixed syntax/workload denominators. They do not establish Kinmokusei syntax
support: its frontend-to-KIR connection is measured separately. The following
direct frontend bridge adds its own `.km` fixture (584 inputs plus an entry
probe), twelve rejection cases and identity/launcher checks. The nested module
is outside the root implementation-coverage denominator above; its new source
lines do not inherit the root's 88.3% measurement. This is initial source
connection evidence, not a Kinmokusei language-completeness percentage.
The next direct-frontend increment adds 9,464 update comparisons (91 values ×
eight integer widths × 13 operators) and an entry probe, with sixteen rejection
cases overall. It broadens the Kinmokusei bridge, not the legacy Go syntax
catalog: complete support remains 29/87 (33.3%), and supported plus partial
remains 67/87 (77.0%). The nested bridge still has no claimed implementation
coverage percentage or whole-language completeness percentage.
The local-const increment adds 1,456 input comparisons (91 values × 16 paths)
plus an entry probe. The three direct-source fixtures total 11,504 inputs plus
three entry probes. Its 22 boundary cases and eight Go/bridge intermediate-
overflow rejection pairs are separate negative evidence, not extra successful
input comparisons. All fixed syntax and root implementation-coverage denominators
remain unchanged; no nested-module percentage is inferred from the root suite.
The contextual-shift increment adds 7,304 comparisons (83 values × eight widths
× 11 contexts) plus one entry probe. The four direct-source fixtures now total
18,808 inputs plus four entry probes. Its 23 boundary rejections and sixteen
Go/bridge overflow pairs remain separate negative evidence. These additions do
not change the 87-family Go-to-Nim catalog or the root coverage denominator.
The scalar-while increment adds 1,456 direct-source comparisons (91 values × 16
paths) plus an entry probe: five bridge fixtures now total 20,264 inputs plus
five entry probes. The 26 bridge boundary rejections, sixteen overflow pairs,
and root loop/ownership validation tests are separate negative/structural evidence.
Go-to-Nim syntax remains 29/87 complete and 67/87 supported-or-partial. Unlike the
preceding bridge-only increments, this changes KIR production code; the earlier
K2h 88.3% implementation figure is historical, not a measurement of this tree.
The following break/continue increment adds another 1,456 direct-source inputs
plus an entry probe. Six bridge fixtures now total 21,720 inputs plus six entry
probes, with 29 bridge boundary rejections and sixteen separate overflow pairs.
Root jump validation/roundtrip/ownership tests supplement that evidence; they do
not change the Go-to-Nim syntax denominator or refresh implementation coverage.

K5a's foreign-C++ increment adds a separate **720-input plus entry-probe**
handwritten-Go/native-C++ comparison through manually constructed KIR. It is not
part of the six direct-source bridge fixtures (21,720 inputs plus six probes),
and does not connect `import cpp`, generated Go foreign calls, or Go-to-Nim
syntax. The 25 invalid declaration/call cases and the native signature checks
(seven rejected and two accepted declarations on each of GCC and Clang) are
separate structural evidence. No fresh implementation coverage was collected.

K5b adds **1,280 inputs plus an entry probe** for ordered stateful foreign-C++
calls. It compares return values, final state, call traces and call counts with
handwritten Go. Together the two constructed-KIR foreign-library workloads have
2,000 inputs plus two probes; they remain separate from the six source-bridge
fixtures. Recursive-effect and owner/generic boundary tests are structural
evidence, not extra language features. Legacy Go-to-Nim syntax remains 29/87
complete and 67/87 including partial support; no new implementation-coverage
percentage or completed `import cpp` connection is implied.

All **39/39 declared differential fixtures** passed their independent oracle and
generated-backend equality gates in the same checked source tree. The five
direct-C fixtures check handwritten Go, generated Nim, and IR-generated C
against the same `682` unsigned-scalar, `1` boolean, `97553` signed
arithmetic/division/shift, `15` local-statement, and `177` conditional-statement
oracles. This is 100% of
the declared differential fixture set, not 100% of Go semantics.

## Reproduction

Run from the project root:

```sh
GO_TO_NIM_SKIP_LSAN=1 go test -count=1 -timeout 30m \
  -coverpkg=./internal/compiler,./internal/ownership,./kir \
  -coverprofile=coverage.out ./internal/compiler ./internal/ownership ./kir
go run ./tools/coverage-report \
  -implementation-profile=coverage.out
```

The coverage command independently runs every declared handwritten Go fixture
with `go test -coverprofile`. `GO_TO_NIM_SKIP_LSAN=1` applies only to the
instrumentation job; standalone LSan execution is kept in the ordinary
verification suite because
LSan cannot operate reliably under the coverage runner's `ptrace` environment.
`p0_import` uses a recursive `-coverpkg` pattern so
its translated dependency package is included. Go 1.27 partitions some cover
blocks and reports different `NumStmt` weights from Go 1.23. The reporter
therefore parses production source and uses `ast.Stmt` nodes as the stable
denominator, while treating cover blocks only as execution-range evidence. A
regression test proves that changing block weights does not change the result;
the differential workload floor remains 90%. Use `-format=json` to inspect all
accepted-feature catalog entries and their fixture names.

Generated-Nim equality, sanitizer results, and memory-leak evidence remain in
[verification-results.md](verification-results.md). This is AST-statement
coverage, not branch, path, timing, allocation, or language-feature coverage.
Rejected and not-yet-supported Go features remain outside the
accepted-feature denominator and are listed in the generated compiler profile
and the project README.
