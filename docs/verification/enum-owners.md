# Managed native enum storage

Run date: 2026-11-15. [API contracts](../cpp-native-enums.md#managed-enum-storage).

This report records the initial unique-owner slice. The subsequent
[shared/weak/bounded enum work](enum-lifetimes.md) expands those payload
profiles. Current owner rejection fixtures check nested owners in place of the
previously unsupported shared/bounded enum cases.

Scoped native C++ enums now compose with `Box<E>`, lexical read-only `Ref<E>`
and `Array<Box<E>>` across all eight fixed-width signed/unsigned integer
representations. The frontend and KIR payload classifiers reuse the existing
generic owner runtime, ownership inference, borrow validation and C++ emission.
There is no enum-specific allocation runtime or special-case result handling.

Enum identity includes the native header, C++ symbol and underlying type. Copies
of enum values are independent snapshots; Box moves preserve owner identity.
An active observer prevents mutation or transfer, and references cannot escape
their validated lifetime. Automatic destruction releases storage. No user-side
manual allocation or deallocation is required.

## Workloads and results

| Permanent test group | Executed scope | Result |
| --- | --- | --- |
| `TestCPPFrontendEnumOwners` | 768 input pairs × eight representations = 6,144 cases; 29 observations per case | Passed, 38.72s |
| `TestCPPFrontendEnumOwnersTransport` | Canonical KIR encode/decode/encode equality | Passed, 0.36s |
| `TestCPPFrontendEnumOwnersShapes` | Eleven executable graphs, including a two-file source module | Passed, 51.06s |
| `TestCPPFrontendEnumOwnersRejections` | Fourteen invalid programs, rejected at their intended stage | Passed, 0.04s |
| `TestCPPFrontendEnumOwnersCompilerMemory` | 27 compiler graphs under ASan/UBSan and full Valgrind | Passed, 275.46s |
| `TestCPPFrontendEnumOwnersAllocations` | 128 iterations × eight representations = 1,024 owner lifecycles | Passed separately, 22.38s |

The differential test compares **178,176 observations per working configuration**
against handwritten, typed Go code. Its oracle uses ordinary Go integer bit
operations, pointer slices, independent value copies, stable sorting and
selection/removal logic, independently of C++ helpers. Inputs comprise 512
deterministic seed pairs and a 16 × 16 boundary-pattern matrix. These are executed
cases, not exhaustive enumeration or a claim of unique input pairs.

The matrix passed Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full
Valgrind. It exercises Box creation/read/write/move, lexical and null references,
prepared array growth, value snapshots, deep clones, transform/reduce callbacks,
native signed ordering, filtering, extraction, insertion, pop and shift. Shapes
also cover owning record fields, native enum results, conditional owner
selection, temporary containers, loop-local destruction and source-module
exports/import aliases. All eleven shapes passed Clang O0/O2 UBSan, ASan/UBSan
and full Valgrind.

Eight invalid programs fail in the frontend: distinct-enum writes, integer
initialization, arrays of references, mismatched owner arrays/references,
nested Boxes, shared enum Boxes and bounded enum Boxes. Six fail downstream
ownership validation: mutation or transfer with live observers, use after
transfer, escaping references, const-array mutation and reuse after a consuming
failed insertion. Invalid programs are analyzed, never compiled and executed.

Compiler-memory coverage comprises **13 valid graphs, six downstream-invalid
graphs and eight frontend-invalid graphs**. Instrumented compiler output or
diagnostics match the ordinary frontend byte for byte. ASan/UBSan and full
Valgrind passed all 27 graphs, including the separate source-module graph.

The selected KIR regression passed **52 top-level groups** (1.173s), including
native enums, owner-array contracts/staging and reference lifetime validation.
The two new owner groups also passed a final isolated run (0.032s). The latter
checks header/representation guards when an enum appears only inside an unused
wrapped signature. All 29 existing scalar-reference rejection subtests passed.
The preceding native-enum flag differential regression passed separately
(344.440s including its complete frontend gate and normal compiler build).

## Allocation and release evidence

The permanent counter probe requires:

- No allocation or release for scalar read/view/write/move after creation;
  writes and moves preserve the original owner identity.
- No allocation/release for prepared array push, with incoming identity retained.
- Exactly five allocations for a four-Box deep clone: one vector and four owners;
  cloned owners have equal values and distinct identities.
- Exactly one owner release for a rejected consuming insertion.
- Exactly one result-vector allocation for range extraction, preserving selected
  owner identities and the source capacity.
- Balanced allocation and release counts at the end of every scoped lifecycle.

All 1,024 lifecycles passed strict counters under Clang O0/O2 UBSan, GCC O2 UBSan
and Clang ASan/UBSan. Valgrind interposes new/delete, so its separate variant
retains value, identity and capacity assertions with full leak checks without
claiming custom-counter measurements.

An initial allocation probe failed its ASan phase-boundary assertion: optimized
new-expression materialization crossed a counter snapshot. Values and identities
were correct. The permanent probe uses volatile factory function pointers to
materialize returned owners/containers before snapshots. This affects only the
measurement boundary; production lowering, optimization flags and exact count
assertions are unchanged. The corrected permanent test passed all five working
configurations in **22.38s** (**119.026s** including a fresh complete frontend
gate). Other source groups passed in the original batch; that original batch's
overall exit status was a failure and is not counted as an all-pass run.

## Static checks and CLI example

Fresh Kenbi gates cover the complete frontend: **196 translation units / 621
reported function-name entries**. Ownership, bounds and initialization are
explicitly file-wide for every unit, with zero findings and zero unsafe vouches.
Static positive controls detect double-free, unvalidated indexing and
uninitialized reads without executing invalid programs. Generated workloads
receive their own three-axis checks before compilation. The frontend's legacy
`memoryFunctions` / `verified` counters are zero; affirmative scope metadata and
positive controls establish the active analyses. No finding suppression or
mandatory-axis reduction is used.

The [CLI example](../../examples/enum-owners.kirsrc) prints `42` and exits zero
under Clang O2 ASan/UBSan, UBSan alone and plain compilation. Its separate Kenbi
gate covers **36 function-name entries**, with all three mandatory axes file-wide,
zero findings and zero unsafe vouches. The flow summary retains `push_back` as a
trusted frontier, so the result is not described as a proof of every library
implementation. Full Valgrind reports **zero errors, 7 allocations / 7 frees,
zero bytes / blocks at exit**. These validated builds use non-PIE flags matching
the permanent sanitizer harness. An earlier ad hoc PIE ASan invocation terminated
with signal 11 and no diagnostic; it is not counted as a passing configuration.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed.
Production `go vet` passed for these packages and KIR. Progress reports were
regenerated. These are targeted checks, not a claim that every repository test
ran. Durations include compilation where applicable and are not runtime
performance benchmarks.

LSan positive controls identify the unsupported ptrace environment. Those skips
provide **no leak-free evidence**. ASan uses `detect_leaks=0`; full Valgrind supplies
the working leak checks.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendEnumOwners' -count=1 -timeout=40m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestNativeEnumOwner' -count=1
```

The example uses the adjacent `native-enum-flags.hpp`; add the examples directory
to the C++ include path. Native enum headers and their owning storage require the
hosted profile. This slice does not admit shared/weak/bounded enum payloads,
aggregate Box payloads, escaping references or owner/reference public C ABI
parameters. General source enum declarations remain future work.

The original 48-goal source catalog remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The selected native inventory remains
**6 complete / 22 partial / 9 pending** of 37; all eighteen managed API goals remain
partial. This work expands existing scopes, so completion counters do not rise.
These figures are not whole-language completion or exhaustive C++ coverage.

## Source provenance

Kenbi was rebuilt from source with a 22-file canonical manifest SHA-256 of
`038c3d0b79ac8812a6afe08b63af538d51a4d1f008ea6dce16e132159bcdbe29`.
Final comparison confirms that all captured checker files still match the live
checkout, whose HEAD is `f3ef337918f8761d57ed504365e18d8fe113a0d3`.
The checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical SHA-256 manifests map relative filenames to file SHA-256 values in
UTF-8 JSON with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Frontend `.cpp` / `.hpp` | 355 | `92d01c87ae8f6c07c7a3c470e68a3bc97d2c20b17bffa2dd911edd9ee7b9c59a` |
| Flat production KIR `.go`, excluding tests | 276 | `03871f82bfdc6ea38a8e53f21e05dbf71c2cd76ba46a96215fb5e53187bbccdd` |

The normal frontend snapshot binary SHA-256 is
`b0a494be5e8d85dab19d2c5dc5436a87ba10527758d9bee6a648e5a0d7116ff0`.
Final verification matches its complete source manifest and binary fingerprint.
The instrumented compiler is independently built. Toolchain: Clang 14.0.0,
GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1, Linux amd64.

## Temporary-file cleanup

After all checker, compiler and test processes completed, the exact task-owned
temporary root was removed, including source/dependency copies, Nim and Go
caches, frontend snapshots, instrumented objects, generated native binaries,
manual counter probes and raw logs. Removed allocated storage: **416.4 MiB**
(unique inodes). Permanent tests, the CLI example and this report remain in the
project; unrelated temporary files were left untouched.
