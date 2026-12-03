# Local rest arrow verification

Date: 2026-11-09.

This records the [scope-bound local rest profile](../cpp-local-rest.md).
Frontend metadata distinguishes lifted local arrows from module declarations.
Rest checks admit these declarations while ordinary capture, function-value,
constraint and ownership checks remain active. Capture-free and captured saved
rest bindings retain a private fixed-ABI target. Immediate calls, aliases and
void optional calls use ordinary rest packing. Default-adapter lookup subtracts
the hidden capture prefix before selecting the visible arity. No KIR schema or
backend-emitter change is introduced.

## Corpus and independent model

Three source modules define a generic observer, a reexport and twelve concrete
callers. The matrix compares **64 input pairs × twelve families**: eight fixed
integer widths, bool, float32/float64 and owning byte strings. Each family
compares **twelve complete owning arrays and three scalar metrics**. This is
**9,216 serialized array results** (`64×12×12`) and **2,304 scalar metrics**
(`64×12×3`) per executed mode; these counts are observations, not unique API
goals. Float copies retain exact bits and strings serialize every byte,
including embedded NUL and multibyte/heap-backed payloads.

The handwritten Go model constructs and clones slices and models omitted
arguments explicitly. It does not parse generated C++ or use KIR for expected
results. Cases include capture-free rest, one/two captures, captures used only
by a default, omitted/provided fixed heads, mixed/empty packs, context-typed fixed-array
spreads, immediate calls,
saved/aliased/optional calls, nested captured callables, lexical type forwarding,
name shadowing and independent array changes. Function arguments needed by a
nested capture are saved in immutable source bindings.

Canonical KIR encode/decode is checked and frontend-only rest, local-function
and capture markers must not escape. A separate native trace fixture exercises
once-only operand/default evaluation with two captures, empty spreads and saved/
immediate optional calls. CLI and separate library clients check ordinary
success paths and keep private rest/capture types out of public headers.

Negative graphs cover mutable/uninitialized/resource captures, capture writes,
escaping local rest functions, mutable aliases, plain Array function annotations,
rest values in arrays, mixed/narrow/wrong arguments, missing fixed slots,
unsupported spreads/default placement, new generic lists on local arrows,
unproved inherited parameters (saved and immediate), direct variadic collection
callbacks and explicit type arguments on saved aliases. Invalid native programs
are never compiled or executed.

## Executed results

The final focused batch passes **eight top-level groups** in **360.834s**.
Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on Linux
amd64.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 64 pairs × twelve families, twelve complete arrays/three metrics per family | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 45.71s |
| Two-capture fixed/default/spread/optional-call effects | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 6.72s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 5.32s |
| Separate C++ client and scalar C ABI calls, 64 × two results | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 7.10s |
| Prior rest/module/generic/capture declaration regressions | Positive/negative source and transport checks | 0.90s |
| 24 invalid source graphs | Ordinary rejection without native output | 0.05s |
| Empty/captured local rest in freestanding mode | Rejection before native output | under 0.01s |
| Compiler, 25 project graphs | ASan/UBSan and full Valgrind | 216.52s |

The compiler corpus contains the valid three-module program and 24 normal
failures. All **25 ASan/UBSan** and **25 Valgrind** cases pass. They compare the
exact baseline KIR output or diagnostic and require invalid programs to exit
normally with status 1. The ASan group takes **187.31s**, including a fresh
instrumented frontend build; its Valgrind group takes **29.03s**. No invalid
native application is compiled or executed. Group times include checking and
compilation and are not application runtime benchmarks.

The effect fixture compares four successive traces **125**, **1257346**,
**125734686** and **1257346869**, plus six complete length/value observations.
Its handwritten Go model builds the trace by evaluating fixed values, omitted
defaults and empty/nonempty spread producers in source order. The immediate
optional call omits a fixed head with two hidden captures, exercising the
corrected default-adapter arity. Separate clients compare exact uint64 results
`x+x+y` with Go, including wraparound, while keeping capture/rest implementation
types out of public headers.

The fresh source-built Kenbi gate checks **165 translation units / 549 reported
function-name entries**, with ownership, bounds and initialization all
`mode=file`, zero findings and no unsafe vouches. Positive static controls must
detect double-free, unchecked indexing and uninitialized reads without executing
those examples. Generated integration units require the same three file-wide
axes before compilation. Zero modeled memory functions is not an allocation
count or proof of every program path.

Full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99` with no reported errors. ASan
halts on errors with integrated leak detection disabled. Three LSan groups
skip after independent controls report ptrace incompatibility; none receives
leak-free credit. No concurrent native workload or TSan result is introduced.

Progress/evidence/generated-document checks pass in **12.063s**. Source compiler
and CLI tests also pass (cached in the final check). Scoped Go vet passes for
KIR, reporting and the source drivers. The entire repository suite was not rerun.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendLocalRest.*$' -count=1 -v -timeout=25m
```

Only ordinary frontend builds reuse a temporary snapshot after a fresh whole-
frontend gate. Source, compiler, flags and binary hashes must match;
instrumented builds never reuse that ordinary executable.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
The current **21-file** Nim/nimble CLI inventory, including working-tree contents,
matches the copied source-built checker. The ordinary frontend snapshot matches
all **295** current C++ source/header files. Inventory hashes use sorted project-
relative paths and SHA256 values as sorted, two-space JSON without a trailing
newline.

Production changes are limited to frontend `syntax.hpp`, `parser.cpp`,
`variadics.hpp`, `variadics.cpp`, `check.cpp`, `capture_lower.cpp`,
`callable_defaults.cpp` and `optional_source_calls.cpp`. KIR and backend emitters
are unchanged.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `6927bf0e62d060c90882fd5bb76c51a3ec6955d38ec640efa95d49aaaeb5e04f` |
| Frontend source inventory | `0bdfcfb5a83387577547ad3fe3f0bfff53a86c18d8e2afa8104820d7bcf577ed` |
| Ordinary frontend executable | `d0c34b5bfb7e892d9f73b6e2f234c0ae3bab068417b4aa50b8a0aa80dc3d9e43` |

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**, with
**48/48** having usable scope and **2/48** fully supported goals. Selected
low-level correspondence remains **6 supported / 22 partial / 9 pending**,
with **28/37** having usable scope; all **18** managed families remain partial.
Function/generic/callable/module/rest scopes expand without changing goal
statuses or denominators. The version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These are capability checklists, not a percentage of the complete C++ language,
TS/npm APIs or remaining engineering effort.

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, the task-owned checker source/executable,
Nim cache, ordinary frontend snapshot, Go build cache, manifests and temporary
logs were removed: **3,261 files / 348,322,871 logical bytes**.
The locator was also removed. Per-test compiler and generated-program
directories are cleaned by the harness; no persistent application/compiler
cache is introduced.
