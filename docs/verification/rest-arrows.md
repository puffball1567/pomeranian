# Module-level rest arrow verification

Date: 2026-11-09.

This records the [module rest arrow contract](../cpp-rest-arrows.md). A frontend
metadata flag identifies module arrow declarations independently of ordinary
named functions and lifted local lambdas. Declaration checks admit private
module arrows without relaxing rest placement, type/copy constraints, overload
eligibility, native ABI restrictions or getter/local-lambda rules. KIR and the
C++ emitter retain the existing call/array forms.

## Corpus and independent model

Four source modules define concrete/generic rest arrows, an anonymous default
rest arrow, an API reexport and twelve concrete callers. The main matrix
compares **64 input pairs × twelve scalar families**: all eight fixed integer
widths, booleans, float32/float64 and owning byte strings. Each family compares
**twelve complete owning arrays and four metrics**: **9,216 serialized array
results** (`64×12×12`) and **3,072 scalar metrics** (`64×12×4`) per executed
mode. These are observations, not unique API goals. Values serialize exact
floating bit patterns and every string byte, including NUL, multibyte and
heap-backed strings. Typed equality determines the count metric independently
of bit-preserving copies, including NaN and signed-zero cases.

The handwritten Go model uses ordinary typed scalar values, explicit slice
clones and append operations. It does not inspect emitted C++ or derive results
from KIR. Cases cover mixed empty/nonempty spreads and values, fixed heads,
omitted/provided fixed defaults, a fully omitted defaulted head, generic
type defaults, inference, explicit specializations, recursive forwarding,
saved/aliased/parenthesized/void-optional calls, nested immutable captures,
independent rest-array changes, and source default/namespace/reexport paths.
The default literal type is tested separately from per-family explicit empty
specializations. Scalar equality counts and two-word library sums are computed
by Go.

Canonical KIR transport rejects escaped frontend rest/spread markers. Three
equivalent named-function/arrow pairs require byte-identical KIR for concrete,
generic and type/value-default declarations. A separate trace fixture checks
left-to-right once-only evaluation of fixed values and spread producers,
default omission and an optional saved-rest call. CLI and separately compiled
library examples check result values and private-helper boundaries.

## Executed results

The final focused batch passes **nine top-level groups** in **486.594s**.
Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on Linux
amd64. The earlier standalone matrix also passes all active modes; it is not
counted as additional unique coverage.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 64 pairs × twelve families, twelve complete arrays/four metrics per family | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 61.65s |
| Three named-function/arrow pairs | Byte-identical canonical KIR | 0.02s |
| Once-only fixed/default/spread/optional-call effects | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 8.60s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 7.52s |
| Separate C++ client and scalar C ABI calls, 64 × two values | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 11.82s |
| Prior named-rest and module-arrow declaration checks | Positive/negative declaration regressions | 0.24s |
| 23 invalid source graphs | Normal rejection before native output | 0.07s |
| Freestanding and three native public signatures | Rejection before native output | 0.01s |
| Compiler, 24 project graphs | ASan/UBSan and full Valgrind | 306.84s |

The compiler corpus contains the valid four-module graph and 23 failures.
All **24 ASan/UBSan** and **24 Valgrind** compiler cases pass. They compare the
baseline JSON output or exact ordinary diagnostic and require rejected graphs
to exit normally with status 1. The ASan group takes **269.95s**, including a
fresh instrumented frontend build; its Valgrind group takes **36.61s**. Group
timings include checking and compilation and are not application speed measurements.
No rejected native application is compiled or executed.

The effect fixture requires intermediate trace **1234567** and final trace
**123456787**, plus six other observations covering copied heads, fixed/rest positions and
lengths. Supplying a defaulted slot skips its
default, empty spread producers still run, and the saved optional call evaluates
its operands once in order. Library wrappers compare exact uint64 wraparound
sums with Go and expose neither rest arrays nor generic helpers in headers.

The fresh source-built Kenbi gate checks **165 translation units / 549 reported
function-name entries**, with ownership, bounds and initialization all
`mode=file`, zero findings and no unsafe vouches. Positive controls detect
double-free, unchecked indexing and uninitialized reads without executing
those invalid examples. Generated integration units require the same three
file-wide axes before compilation. Zero modeled memory functions is not a
count of compiler allocations or proof of every path.

Full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99` without reported errors. ASan
halts on errors with integrated leak detection disabled. Three LSan groups
skip after independent controls report ptrace incompatibility; none receives
leak-free credit. No concurrent native workload or TSan result is introduced.

Progress/evidence/generated-document consistency checks pass in **18.071s**;
source compiler and CLI tests pass in **0.049s** and **0.016s**. Scoped Go vet
passes for KIR, reporting and source compiler/CLI drivers. The complete
repository suite was not rerun.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendRestArrows.*$' -count=1 -v -timeout=25m
```

Only ordinary frontend builds reuse a task-local snapshot after a fresh whole-
frontend gate. Source, compiler, flags and binary hashes must match. Instrumented
builds never reuse that ordinary binary.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
The **21-file** Nim/nimble CLI inventory, including working-tree contents,
matches the copied source-built checker. The ordinary frontend snapshot matches
all **295** current C++ source/header files. Inventories hash sorted project-
relative paths and SHA256 values as sorted, two-space JSON without a trailing
newline. Production changes are limited to `frontend/cpp/syntax.hpp`,
`frontend/cpp/parser.cpp` and `frontend/cpp/variadics.cpp`; there is no KIR schema
or backend-emitter change.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `8be2c82394d84ad9ffe714be1cdcfff791e050aa7d089b9e3e04e67308d2a19a` |
| Frontend source inventory | `f58a68999e5d8c9ae2e0ef99e9d66a7a7bfa81f2721dc2f152226a3c36f49379` |
| Ordinary frontend executable | `26c3d4149e77f62635dedf45bf2540d0d28debefbfc7010f39314f876a1be6bd` |

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**:
**48/48** have usable scope and **2/48** are fully supported goals. Selected
low-level correspondence remains **6 supported / 22 partial / 9 pending**,
with **28/37** having usable scope. All **18** managed families remain partial.
Function/generic/callable/module/rest scopes expand without changing status or
denominators. The version-2 correspondence fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These checklists are not a percentage of the entire C++ language, TS/npm API
compatibility or remaining engineering effort.

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all processes completed, the task-owned checker source/executable, Nim
cache, ordinary frontend snapshot, Go build cache, manifests and temporary logs
were removed: **3,217 files / 270,862,371 logical bytes**.
The locator was also removed. Per-test compiler and generated-program
directories are cleaned by the harness. No persistent application/compiler
cache is introduced.
