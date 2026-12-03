# Borrowed generic callback inference verification

Run date: 2026-11-18 (JST).
[Language contract](../cpp-borrowed-callback-inference.md).

## Scope and observable behavior

Direct owning class methods infer closed type arguments before entering the
private borrowed callback transport. The shared inference combines receiver,
element, optional int64 index and reduction-seed evidence. Explicit prefixes,
dependent defaults and constraints retain the ordinary callback policy. A fully
determined explicit/default selection is materialized in full before KIR
serialization. No KIR schema field or runtime operation is added.

The typed workload covers all seventeen borrowed array algorithm families with
bool, eight fixed-width integers, float32, float64 and strings. Fixed and dynamic
arrays retain their existing result shapes. Dynamic lengths range from zero
through five. Input observations combine boundary, consecutive and deterministic
random seeds; observations may repeat and are not an exhaustive input count.
The return values contain every output element, array length, checked-search
status, reduction result and receiver counter. Float values compare complete
bits, including NaNs and signed zeros. Strings compare every byte, including
embedded NUL and multibyte text.

The independent handwritten generic Go oracle uses ordinary map/filter/fold
loops, merges separate value runs for the constant comparator and caches keys
before Go's stable sort. Its counter records every callback, including
short-circuit and empty-input behavior. It does not obtain expected output from
generated C++ or the compiler's intermediate representation.

The typed matrix checks **1,550 input observations × twelve payload types**,
with **1,281,156 complete values per working mode**. All values match in
**Clang O0, Clang O2, GCC, ASan/UBSan and full Valgrind**. The ordinary
Clang/GCC comparison modes also use UBSan. LSan reports ptrace incompatibility;
its skipped variants provide no leak evidence. The working leak check is full
Valgrind. Nine source compositions and the CLI example return `42` in all five
working modes.

## Lifetime and allocation checks

The source contract test checks seventeen operation families and **396 inferred
generic targets / 396 mutable NoConsume receiver positions**. It also checks
twelve inferred int64 index types, twenty-four element-selected default
bindings and twelve explicit type prefixes. Every borrowed target carries its
complete closed specialization. No owner-bearing target escapes as a public
function reference.

Nine executable compositions cover narrow contextual seeds, distinct element
and accumulator types, an unused default referring to an earlier parameter,
fully resolved explicit prefixes, a seed that mutates the receiver exactly
once, unchanged explicit specialization, structural comparable records and a
result-only defaulted key type. Nine invalid programs cover incompatible
constraints, unsigned indices, an explicit/default type conflicting with the
element, a missing result-only type argument, readonly mutation, temporary
direct receivers, owner-bearing results and an unresolved symbolic caller.
Invalid programs are rejected without execution.

The scalar allocation workload performs **1,024 evaluations × 384 inferred
generic callback invocations = 393,216 invocations**. It compares 4,096 values
with handwritten Go checksum **6455217135430884227** and permits at most one
payload allocation and one extra
simultaneously live payload per evaluation, with balanced releases. Compiler
elision is allowed. Valgrind runs the same checksum workload independently with
counter assertions disabled. This probes allocation growth, not execution speed
or allocations in arbitrary string/container payloads.

The compiler memory workload contains **20 valid/invalid graphs**: two typed
and scalar programs, nine valid compositions and nine invalid programs.
An independently built ASan/UBSan frontend and full Valgrind on the ordinary
frontend reproduce baseline transport and rejection diagnostics byte for byte. Driver tests also
reject ownership failures that pass raw frontend transport. ASan uses non-PIE,
DWARF4, fatal findings and `detect_leaks=0`; Valgrind checks every leak kind with
full leak checking and error exit 99. No stack/heap exhaustion, intentional
runtime crash or invalid-memory positive-control program is executed.

The published CLI example returns `42` in ordinary Clang O2/UBSan,
ASan/UBSan and an unsuppressed full Valgrind run:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 7 allocs, 7 frees, 77,097 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

This separately recorded Valgrind binary includes UBSan. These are complete
process totals, including runtime/I/O allocations, not callback-only counts.
The example's generated Kenbi report contains 35 function-name entries and
eight modeled memory functions / eight verified, with the three mandatory axes
file-wide, no findings and no unsafe vouches. That denominator belongs to this
example, not the compiler implementation.

## Static checks and provenance

A current-source, unmodified Kenbi release build checks C++ before compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. All **206 implementation translation units / 646 reported
function-name entries** have file-wide ownership, bounds and initialization
checking, no unchecked names, no findings and no unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters; they are not
the number of implementation functions or memory accesses checked.

Generated native workloads are also checked before compilation. This measures
the implemented checker and the executed workloads; it is not a proof of every
possible program or all memory accesses.

Digest convention: sort relative names, then hash each UTF-8 name, NUL, complete
file bytes and NUL with SHA-256. The frontend inventory includes `.cpp` and
`.hpp`; KIR includes production `.go`. Captured checker sources and its package
manifest exclude the separately recorded dependency.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 375 | `fde797f48ea1c5d14ea8f5f9539aba9a69e46490ece5f683a01dce58f7efa4b3` |
| KIR production Go | 292 | `82a2b0d5a80a4ad517d8ae66a22993e8fc29c4613031b50949a107c5bdfdc73e` |
| Unmodified Kenbi snapshot | 22 | `d15b4a7b4ea920cefb9cdeb470d7f09a70d17bb5a3fd4aa0e4353dbdcb3232e7` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi binary SHA-256:
`b6f888db7a6be0705d29aa10783abb9c824f001c16f4dd12f13496b20b100cad`.
It was built with Nim 2.2.10 and `-d:release`.

Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64 and Valgrind 3.18.1.
The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is
`6d2d5794f130c1d5f5b0bef109fd887727eebbff300bf8f5f30e78b720310eab`;
the compiler binary SHA-256 is
`31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Ordinary reuse verifies source, compiler, flag and binary hashes. Instrumented
builds remain independent. CMake configured with Clang and contains all 206
implementation units exactly once. This checks manifest/configuration parity,
not a separate full CMake release build.

All **eight new source groups / 22 selected source and regression groups** pass.
All **54 selected KIR groups** pass, including relevant borrowed transport,
mutable-value borrow guards, generic snapshots, array algorithms and native
owner-array safety workloads. Retained source cases exercise ordinary generic
callback inference, copy-value method callbacks, evaluation side effects and
borrowed sort/callback contract rejection. This includes full native matrices
for both ordinary inference and copy-value method callbacks.

The coverage-report, sourcecompiler, sourcecli and Hakuryu CLI package tests
pass, together with selected five-package `go vet` checks (KIR and those four
packages). An additional full frontend-test vet invocation reports the oracle's
intentional self-assignment and oversized-shift cases; those checks are not
included in the passing five-package result. This is selected verification,
not an unfiltered repository-wide regression claim.

From the project root, with a current-source release-built checker:

```sh
KIR_KENBI=<release-built-kenbi> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendBorrowedInference' -timeout=40m -count=1 -v
```

The explicit package budget accommodates independent instrumented builds and
native workloads. Individual checker, build and execution deadlines remain
enabled. Use task-local `TMPDIR` and `GOCACHE`, then remove them after recording
results.

Planning denominators remain source **2 complete / 46 partial / 0 pending of
48**, low-level correspondence **6 complete / 22 partial / 9 pending of 37** and
managed APIs **0 complete / 18 partial / 0 pending of 18**. This extends the
usable scope of partial goals; seventeen borrowed array families are not a
general C++ grammar coverage percentage.

The task-local verification tree, including checker copies, binaries, CMake
output, logs and Go/Nim caches, was deleted after recording results. Allocated
blocks were counted once per `(device, inode)` with `st_blocks × 512`:
**408,363,008 bytes (389.45 MiB)** across 3,666 unique entries
were removed. No unrelated temporary files were deleted.
