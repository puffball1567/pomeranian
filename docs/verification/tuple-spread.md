# Tuple spread and rest verification

Run date 2026-11-11. [Language reference](../cpp-tuple-spread.md).

The focused workload covers contextual concatenation of positional tuples
and fixed arrays, tuple rest bindings and assignments, empty tuple aliases,
Map pair rest patterns and the 64-position boundary. Twelve scalar families
are compared to independently assembled handwritten Go observations. The
comparison retains every result position, string byte and floating-point
bit pattern. Separate trace and owning-container cases check source order,
once-only evaluation, empty-segment effects and independent copies.

All compiler C++ is checked by source-current Kenbi before compilation.
Generated C++ has the same ownership, bounds and initialization gate.
Compiler input graphs compare ordinary, ASan/UBSan and full Valgrind output
and normal diagnostic/exit behavior. LSan is used only if an independent
runtime control succeeds.

## Results

The tuple matrix passed **512 input pairs × twelve scalar families**:
**6,144 tuple observations and 36,864 scalar result positions per native
configuration**. Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan and full
Valgrind reproduced the handwritten Go output. KIR encode/decode retained
identical canonical bytes.

Seven shape cases passed Clang O0/O2, ASan/UBSan and full Valgrind. They
include empty aliases/results/rest, contextual inline literals, direct Map
rest patterns, rest reassignment, omitted positions, owning Maps/callbacks
and 64-position tuples. Twelve invalid programs produced normal source
errors with empty generated output, including runtime-sized arrays, wrong
arity/types, nonpositional records and unproved generic storage.

The corrected effects fixture passed **17 inputs** under Clang O0/O2,
GCC, ASan/UBSan and full Valgrind. All eight observations matched the Go
expectation, including trace **1234**, retained scalar values and array
lengths **1** before and **2** after whole-tuple replacement. That fixture uses whole-tuple replacement; later indexed-write support is
covered by [its separate verification](tuple-writes.md).

The freestanding test passed **203 handwritten Go comparisons** under
Clang O0/O2, ASan/UBSan and full Valgrind. Its core object had no undefined
symbols or writable static storage. A two-field record budget and two-slot
array budget were sufficient; record budgets zero and one were rejected.
The freestanding group took **6.03s**. Its parent invocation retained a
separate effects fixture failure, documented below.

The CLI example returned **42** under Clang O2/UBSan and full Valgrind.
Valgrind reported **zero errors and zero bytes in use at exit**. Its generated
C++ passed Kenbi before native compilation. The ordinary CMake/Ninja Release
build passed; its KIR was byte-identical to the test frontend for both the
new spread example and the tuple-alias example.

LSan's independent runtime control reported a ptrace diagnostic. Those
checks were explicitly skipped and supply **no LSan leak-free evidence**.
ASan runs used `detect_leaks=0`; the completed leak evidence comes from full
Valgrind with every leak kind treated as an error.

The first **330.862s** batch passed the matrix, all seven shapes, twelve
rejections and the selected existing regressions. Its effects and
freestanding fixtures used an unsupported indexed write and an oversized
pattern; compiler-memory baselining stopped at the effects fixture. The
next **116.119s** invocation passed freestanding but found an incorrect
append builtin spelling in the effects fixture. These were test-fixture
corrections; the C++ implementation and ordinary frontend snapshot did not
change between runs. The final corrected effects/compiler-memory invocation
passed in **328.865s**.

## Compiler and regression checks

The compiler passed **22 input graphs: ten accepted and twelve normal
rejections**. ASan/UBSan and full Valgrind reproduced ordinary KIR output,
diagnostics and exit status for every graph. LSan was explicitly skipped
after its independent runtime control failed. This workload instruments
the compiler implementation as well as the separately tested generated code.
The compiler-memory group took **226.92s**: **197.66s** for ASan/UBSan
including its build, and **29.05s** for full Valgrind.


The source-current checker passed positive controls before C++ compilation.
All **173 translation units** and **561 reported function-name entries**
had file-wide ownership, bounds and initialization scope, with no findings
or unsafe vouches. These are scope counts, not statement or syntax coverage.

The focused KIR contracts and adjacent record/array/Map snapshot and
ownership checks passed. The full `internal/sourcecompiler`,
`internal/sourcecli` and `tools/coverage-report` package tests passed, as did
scoped `go vet` for those packages and `kir`. Existing source regressions
covered fixed/dynamic array spreads, destructuring, tuple alias shapes,
Map pair errors and multiple results. No full repository regression is
claimed.

## Reproduction

Use a Kenbi executable built from the current checker sources. The frontend
test harness gates C++ compilation and executes both compiler and generated
code checks.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TupleSpread.*|TupleAliasShapes|TupleAliasRejections|MapPairsRejections|MultipleResults.*|ArraySpread(Differential|Rejections|SingleEvaluation|Limits)|DynamicArraySpread.*|Destructuring(Differential|ScopeAndCopies|SingleEvaluation|Rejections))$' \
  -count=1 -v -timeout=30m

go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
```

## Build identity

Tools: Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**, Go **1.26.10**,
CMake **3.22.1**, Ninja **1.10.1**, Linux x86-64.

| Artifact | SHA-256 or revision |
| --- | --- |
| Kenbi checkout revision | `ff75a5db81d1badb37a546f8efb104499653bb28` |
| Checker inventory, 21 files | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Fresh checker binary | `19203cedab52ab2440653e7413bcee1fc9c3d8d50b45b5d807bea1f9ddce8854` |
| Ordinary frontend binary | `85f94ee55921a4e268d002d9ae51493097d9001324d7d0d4a745b49266ce9a42` |
| Ordinary frontend manifest, 309 source/header files | `7bf6c564e36ce918c205ee3f789e4e6dd860e5e150421698529ca587429cb8d2` |
| Sorted source/header inventory | `9a9bfaf81f0fcb7df4fa470d2c552f9c7642a5ddcfda824c42558b00b6794b33` |
| C++ compiler binary | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |

The source/header inventory digest uses sorted JSON with ordinary Python
JSON separators. The manifest records individual source hashes and compiler
flags. Checker hashes matched the checkout after testing.

## Progress accounting

This expands existing partial capabilities. The original source plan remains
**2 complete, 46 partial, zero pending / 48**. The selected low-level C++
correspondence remains **6 complete, 22 partial, 9 pending / 37**; managed API
rows remain **18 partial / 18**. The version 2 inventory fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
No denominator or goal was changed to earn progress credit.


## Temporary artifact cleanup

Removed the task-owned temporary compiler/checker builds, native fixtures,
instrumentation binaries, logs and Go cache after verification: **3,489
files, 428,077,050 logical bytes**. Project sources, examples and verification
documents remain available.
