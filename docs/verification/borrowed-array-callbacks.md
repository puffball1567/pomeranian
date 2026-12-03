# Borrowed receivers in synchronous array algorithms

Run date: 2026-11-18 (JST).
[Language and KIR contract](../cpp-borrowed-array-callbacks.md).

## Executed scope

Fifteen synchronous algorithm families now accept statically selected callback
targets with retained NoConsume receiver environments. No owner-bearing public
function-pointer type is introduced. Independent input, environment and
seed/fallback values are staged before the final compatible receiver borrows.
The C++ emitter reuses the ordinary array loops and small reference wrappers.

The handwritten generic Go oracle holds an actual typed mutable value in a
closure and independently spells out traversal. Payloads are bool, all eight
fixed-width integer types, float32, float64 and strings. Float copies compare
complete bits, including signed zeros and NaN payloads; strings compare every
byte. The input set contains 1,550 observations: thirteen boundary seeds,
1,025 consecutive seeds and 512 deterministic random seeds. Observations may
repeat; this is not an exhaustive or distinct-input count.

| Workload | Executed observations per working mode |
| --- | ---: |
| Typed state sharing across map, filter, folds, find and flatMap | 1,550 × 12 payloads × 21 values = **390,600 values** |
| Fixed-array traversal, indices, short circuit and empty input | 1,550 × 30 values = **46,500 values** |
| Equivalent dynamic-array traversal and empty input | 1,550 × 30 values = **46,500 values** |
| Total new exact-value comparisons | **483,600 values** |

All values matched in Clang O0, Clang O2, GCC, ASan/UBSan and full Valgrind.
The ordinary Clang/GCC modes also enable UBSan. Static source contracts cover
all fifteen operation names and **116 stable NoConsume receiver positions** in
the typed, fixed-order and sixteen composition graphs. Receiver modes are
readonly or mutable borrows, never consume. Public function references retain
the existing value-ABI type validation.

The sixteen compositions return `42` in all five working modes. They cover
saved methods, inline/local arrows, value-prefix and indexed captures, multiple
receivers, nested algorithms, stable direct readonly/mutable member callbacks,
closed generic method bindings, narrow reduction literals and a receiver owning
a Box array. Ten invalid programs reject owner reuse after transfer, receiver
consumption/rebinding, owner-bearing input/results, unsupported sorting,
incorrect visible parameters, readonly receiver mutation, temporary member
receiver transport and callable escape. Invalid programs are never executed.

A previously rejected borrowed map callback was promoted to an executable
regression returning `0` in all five modes. The retained older rejection suite
now checks unsupported sorting at that position; its ordinary callback-escape
and ownership rejection cases remain present and pass.

## Allocation and memory evidence

The scalar probe runs **1,024 evaluations × 195 receiver calls = 199,680 calls**
and compares 4,096 output values with handwritten Go checksum
**16682905535412496259**. Every evaluation permits at most one payload
allocation and one additional simultaneously live payload, with balanced
releases. Compiler elision is allowed. The counter checks pass in Clang O0/O2,
GCC and ASan/UBSan; Valgrind separately checks the same checksum workload.
This measures allocation growth, not execution speed. Independent value and
collection snapshots retain their ordinary storage costs.

The compiler memory workload contains **28 graphs**: the typed and fixed-order
programs, sixteen compositions and ten invalid programs. Independently built
ASan/UBSan and full Valgrind runs match the ordinary frontend output byte for
byte, including frontend rejection diagnostics. KIR-only rejections are checked
by the driver tests rather than described as frontend parser rejections.

ASan uses non-PIE binaries, DWARF4, `detect_leaks=0` and fatal sanitizer findings.
Valgrind enables full leak checking, all leak kinds and error exit 99. LSan's
runtime control reports ptrace incompatibility in this environment; skipped
LSan variants provide **no leak-free evidence**. Full Valgrind supplies the
working leak check. No intentional runtime crash, invalid native-program
execution or allocator-exhaustion workload is added.

The published CLI example returns `42` in O0/O2, GCC, ASan/UBSan and Valgrind.
An additional unsuppressed Valgrind run records:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

Those process totals include C++ runtime/I/O storage. They are not an
algorithm-only allocation benchmark. The final KIR emitter reproduces the
checked example byte for byte.

## Kenbi gate and checker provenance

Every C++ test process first runs static-only double-free, unchecked-index and
uninitialized-read positive controls. The selected release-built Kenbi then
checks **205 implementation translation units / 645 reported function-name
entries**, with file-wide ownership, bounds and initialization, no unchecked
function names, no findings and no unsafe vouches. Implementation
`memoryFunctions` and `verified` are both zero; these are the checker's modeled
operation counters, not a count of all implementation functions.

Generated programs are checked before native compilation. The separately
recorded CLI example reports **35 function-name entries**, file-wide coverage
on the three mandatory axes, **8 modeled memory functions / 8 verified**, no
findings and no unsafe vouches. The eight-function denominator belongs to that
example and must not be applied to the compiler implementation.

The current-source checker snapshot required a build-only repair in Kenbi's
`src/frontend_c.nim`: two calls to the existing setjmp read collector omitted
its newly required context parameter. The validation copy forwards that same
`ctx` at both call sites:

```nim
findReads(ch, clobbered, seen, reads, sjLine, ctx)
findReads(st, clobbered, seen, reads, site.line, ctx)
```

The original checker checkout is unchanged. No checker axis, annotation or
finding was disabled. This is a build correction, not a false-positive finding
or an upstream defect claim. The release build and all static controls use the
repaired snapshot consistently.

Digest convention below: sort relative file names, then hash each UTF-8 name,
NUL, complete file bytes and NUL with SHA-256. Frontend inventory includes
`.cpp`/`.hpp`; KIR inventory includes production `.go` files. Checker inventory
includes captured source files and its package manifest; the dependency is
captured separately.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 373 | `60bcbea0647699aec56e62a4674ab3430db581f91f02b084da3189fad07b0621` |
| KIR production Go | 292 | `97b3b53ad83e392cb02a1a03ea6c12d6c51e814d707cb9556ce028cc5414adb3` |
| Original Kenbi snapshot | 22 | `419143bd104910ba07b8c2b46e97ffde4720d6a5bc4dcfffe77bad9bf59363b5` |
| Repaired Kenbi snapshot | 22 | `8c4d55522e8c238a5a9dc656bde9eec0a16cf540b68ad7e5ad54332e3186e4e7` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi 0.1.3 was release-built with Nim 2.2.10. Checker binary SHA-256:
`f5d5596a111196c174c6cc5069e05d867a10fd07e7e8a3b28e2025e078402462`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64 and Valgrind 3.18.1.
The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is
`58b8da7c1eb684d2ff2cd7a2c793a885c0e89d1d421a6ede7c226f71e05c8160`;
the compiler binary SHA-256 is
`31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Ordinary reuse verifies source, flags, compiler and binary hashes. Instrumented
compiler builds are independent. CMake configured with Clang and lists all
205 implementation units exactly once; this is manifest/configuration parity,
not an additional full CMake release build.

## Regression selection and interpretation

All **eleven new source groups** have passing results across the batches.
All **27 unique selected source/regression groups** have passing results after
focused reruns, including the retained captured-call matrix's 334,800 values
per working mode. **140 selected KIR groups**, the coverage-report,
sourcecompiler, sourcecli and Hakuryu CLI packages, and selected five-package
`go vet` checks pass. These are selected checks, not a claim that every test in
the repository or the unfiltered KIR suite was rerun successfully.

Related validation restores generic mutable-reference calls on stable provably independent
value variables. Readonly storage, temporaries and unsequenced mutable/read
aliases still reject; mutation inference includes these value-reference calls.
Older expectations for supported Box-array selection, floating native scalar
profiles and now-ordered value snapshots are updated without weakening the
remaining owner/alias checks.

The initial long source batch exceeded the Go driver's default package timeout
while a retained regression's Valgrind variant was running. All nine new
feature groups in that batch already had passing results, and the remaining retained matrix
and rejection groups were rerun successfully with an explicit package budget.
A stale old rejection for the newly supported callback was also corrected and
rerun. Neither the terminated batch nor skipped LSan variants are represented
as a complete successful run. Individual Kenbi, compiler and native execution
deadlines remain enabled.

Reproduce the new feature workload from the project root with a selected
release-built checker:

```sh
KIR_KENBI=<release-built-kenbi> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendBorrowedArrayCallbacks' -timeout=40m -count=1 -v
```

The package budget accommodates separate instrumented builds and generated
workloads. Use a task-local `TMPDIR` and `GOCACHE` and remove them after the run.

The versioned planning denominators are unchanged: source plan **2 complete /
46 partial / 0 pending of 48**; selected low-level correspondence **6 complete /
22 partial / 9 pending of 37**; managed API inventory **0 complete / 18 partial /
0 pending of 18**. This work expands executable scope inside partial goals.
Fifteen accepted borrowed algorithm families do not establish general C++
grammar coverage, escaping closure support or language completion.

The task-local verification tree, including checker copies, ordinary/instrumented
binaries, CMake output, logs and Go/Nim caches, was deleted after recording these
results. Allocated-block accounting used unique `(device, inode)` pairs and
`st_blocks × 512`: **946,479,104 bytes (902.63 MiB)** across
4,411 unique entries were removed. This counts allocated blocks rather than
logical file lengths; no unrelated temporary files were deleted.
