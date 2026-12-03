# Tuple sequence verification

Run date 2026-11-11. [Language reference](../cpp-tuple-sequences.md).

The focused workload compares tuple length, uniform fixed-array conversion,
direct iteration, copy snapshots and relative checked access with handwritten
Go. Twelve scalar families preserve complete array contents, string bytes and
floating-point bits. Effects include heterogeneous owning temporaries and
empty tuple calls, ensuring length/conversion do not erase operand evaluation.

Source-current Kenbi precedes native compilation. Compiler graphs and native
fixtures run under applicable ASan/UBSan and full Valgrind checks. LSan requires
an independently working runtime control. Freestanding scalar tuples retain
the configured record/array storage budgets.

## Results

The final native invocation passed in **356.504s**, including Kenbi and the
existing checked-sequence regressions. The tuple matrix passed **512 input
pairs × twelve scalar families = 6,144 typed cases per native configuration**.
Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan and full Valgrind matched
all returned arrays, checked-result flags/values and length observations.
KIR encode/decode retained identical canonical bytes.

The effects test passed **17 inputs**, matching trace **1234567** and all nine
result positions. Heterogeneous/empty length calls and empty conversions kept
their side effects. Temporary conversions, direct iteration and checked
relative access evaluated their operands once in source order.

All **ten shape cases** passed Clang O0/O2, ASan/UBSan and full Valgrind.
They cover explicit empty element types, heterogeneous length, string
conversion, nested owning arrays/Maps, function fields, declared extension
precedence, singleton round trips, loop control and the 64-position boundary.
All **fourteen rejection cases** returned normal source errors with empty
output. They include heterogeneous/unproved copies, missing empty element
types, wrong argument/type counts, invalid element/index types, detached
methods and invalid length use.

Freestanding tuple sequences matched **203 handwritten Go inputs** under
Clang O0/O2, ASan/UBSan and full Valgrind. The core object had no undefined
symbols or writable static storage. Two array slots and two record fields
were sufficient; record budgets zero and one were rejected. The related
checked-sequence freestanding audit also passed with the final standard
checked-access implementation, without an exception/runtime link dependency.

The main CLI example returned **42** under Clang O2/UBSan and full Valgrind.
The owner-length CLI example returned **42** under ordinary Clang O2,
ASan/UBSan and full Valgrind. Both generated sources passed all three Kenbi
axes before compilation. Valgrind reported zero errors and zero bytes in use
at exit. A separate owner-to-array source returned an ordinary copy-proof
error, confirming that length observation did not enable owner copying.

LSan's independent runtime control reported an unavailable ptrace diagnostic.
Those checks were explicitly skipped and provide no LSan leak-free evidence.
ASan used `detect_leaks=0`; leak evidence comes from full Valgrind with all
leak kinds treated as errors.

## Compiler memory verification

The new compiler workload passed **27 input graphs: thirteen accepted and
fourteen normal rejections**. ASan/UBSan and full Valgrind reproduced ordinary
KIR, diagnostics and exit status for every graph. Its **38.45s** invocation
reused the already instrumented frontend: **0.38s** for ASan/UBSan execution
and **37.85s** for full Valgrind.

Related collection-method and checked-sequence compiler workloads passed
**45** and **44** graphs respectively under the same instrumentation. The
collection workload's ASan/UBSan phase took **223.29s**, including the shared
instrumented frontend build. All compiler workloads used the same C++ source
identity; changing the Go C++ runtime emitter did not alter that frontend.

Source-current Kenbi passed its positive controls before native compilation.
All **175 translation units** and **566 reported function-name entries**
had file-wide ownership, bounds and initialization scope, with no findings
or unsafe vouches. These are scope counts, not statement or syntax coverage.

## Checked access and regressions

A generated generic `Range` helper initially failed the full bounds gate for
its `input[position]` access. Its final implementation keeps an explicit
terminal bound check and uses the standard containers' checked
`input.at(position)` access. The complete generated example then passed
Kenbi. A separate concrete `std::array` guard control passed; no checker bug
is claimed, and no unsafe annotation or checker-axis exemption was added.
Rejected generated sources were not compiled or executed.

The initial **1080.815s** focused invocation retained these generated-code
gate failures, so it is not a full pass. Its compiler-memory workloads and
unaffected tuple/collection regressions passed. Two intermediate invocations
were stopped to avoid repeating instrumented compiler builds. The final
**356.504s** native invocation passed after the runtime helper change; the
unchanged compiler's memory results are reported separately above.

Final checked-sequence regressions include **512 input pairs × twelve
families × 70 observations**, **905 byte/index rows × 33 observations**,
all eight integer index widths, Map sizes, effects, library clients and a
freestanding object audit. Focused KIR tuple/sequence/value-path contracts
passed. Full `tools/coverage-report`, `internal/sourcecompiler` and
`internal/sourcecli` tests passed, as did scoped `go vet` for those packages
and `kir`. The CMake source manifest check passed; no separate CMake build
or full repository regression is claimed for this run.

## Reproduction

Use a Kenbi executable built from current checker sources. The harness gates
compiler and generated C++ before native compilation.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TupleSequences.*|SequenceAccess|CollectionMethods)$' \
  -count=1 -v -timeout=30m

go test -buildvcs=false ./kir \
  -run '^Test(TupleSequenceContracts|TupleConcatContract|SequenceSnapshot.*|SequenceAccess.*|ValuePathValidation)$'
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli
```

When reusing an already verified compiler-memory run, select the native tuple
tests explicitly and use `-skip '/CompilerMemory'` for nested related groups.
The slash is required for Go's subtest matcher; the literal substring alone
does not exclude a nested compiler-memory group.

## Build identity

Clang **14.0.0**, GCC **11.4.0**, Valgrind **3.18.1**, Go **1.26.10**, Linux
x86-64. Checker source hashes matched the checkout after verification.

| Artifact | SHA-256 or revision |
| --- | --- |
| Kenbi checkout revision | `ff75a5db81d1badb37a546f8efb104499653bb28` |
| Checker inventory, 21 source/package files | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Fresh checker binary | `56b9d32b4dab0ec5414e673e30e54acbf97aadf64e3dae8d05ec0218eb1d3637` |
| Ordinary frontend binary | `dabff34b0058717e0783ef03063626e92cc009c7d9e0c50361d4ab5f77a86142` |
| Ordinary frontend manifest, 313 source/header files | `6c72355c79b112c125e4e0d5d1695e95ec5865a812ca41974701e2987e10fa6d` |
| Sorted source/header inventory | `0cb7e7cd6905fa89b8fea51ccd3ae3c415b8e96865b4498d29b6514a54ad8a88` |
| C++ compiler binary | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |

Inventory digests use sorted JSON with ordinary Python JSON separators; the
checker inventory additionally uses two-space indentation. The frontend
manifest records source hashes and compiler flags.

## Progress accounting

This expands existing partial capabilities. The original source plan remains
**2 complete, 46 partial, zero pending / 48**. Selected low-level correspondence
remains **6 complete, 22 partial, 9 pending / 37**; managed APIs remain
**18 partial / 18**. Version 2 fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
No denominator or goal was changed to earn progress credit.


## Temporary artifact cleanup

Removed task-owned compiler/checker builds, native fixtures, instrumentation
binaries, intermediate probes, logs and Go cache after verification:
**3,653 files, 642,683,076 logical bytes**. Project sources, examples and
verification documents remain available.
