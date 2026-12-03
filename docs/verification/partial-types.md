# Partial explicit type inference verification

Date: 2026-11-10.

This records the [partial type-prefix profile](../cpp-partial-type-inference.md).
Shared prefix normalization preserves fully selected explicit/default behavior.
Incomplete prefixes seed operand/context deduction, including bound receiver
checks. Every result still passes ordinary constraints and copy proofs. All
selection finishes in the frontend; the KIR schema is unchanged. Related
owning-array algorithm emission now uses const iterator traversal instead of
indexing a generic buffer. Callback positions, reverse folds and early exits
retain their prior semantics, with explicit whole-file bounds/init checks.

## Corpus and independent model

A five-file star-reexport diamond publishes generic named functions and an
arrow. The matrix compares **64 input pairs × twelve families**: eight fixed
integer widths, bool, float32/float64 and owning byte strings. Each family
returns **six complete arrays, eight scalar/string values and two metrics**.
That is **4,608 arrays**, **6,144 values** and **1,536 metrics** per executed mode.
These are serialized observations, not unique API goals or a language coverage
percentage. Float observations preserve bits; strings compare every byte,
including NUL, multibyte and heap-backed payloads.

The handwritten Go model uses genuine partial generic calls with an explicit
int8 prefix, inferred value types and explicit slice cloning. Expected values
neither parse generated C++ nor derive from KIR. Cases cover named/rest/static/
instance/module-arrow calls, typed free/bound references, earlier-operand array
and callback contexts, inferred fixed spreads, fixed-array results, mixed
required/default parameters and constrained lexical forwarding. Complete
explicit/default selection still yields uint8 255, and an otherwise unused
trailing string default produces an empty string array. KIR transport must be
canonical and frontend-only spread/checked markers cannot escape.

A separate Go trace compares **123**, **12345426** and **12345426789**, followed
by four complete value/length observations. It includes a partially specified
rest call with a fixed-array producer and an optional void generic call.
Operands and target bodies execute once in source order. Additional native
checks combine owning records, dynamic strings, callback fields, fixed uint8
literal context, result-only function annotations and frozen receiver-only
bound deduction. Mutating a result preserves earlier records and saved arrays.
A two-type explicit prefix uses an owning string and uint16, with the remaining
value inferred in both a call and a function reference; a missing unsigned type
is also inferred from a uint16 operand. Its result matches a handwritten Go
three-parameter generic call with two explicit types.

Concrete C++/C ABI wrapper clients compare 64 pairs × two complete uint64
results with Go, including wraparound, while generic signatures remain private.
The CLI example returns 42 using a string-valued partial call and an int64
function-value context.

Eighteen invalid graphs cover explicit range/type conflicts, excess arguments,
unresolved or incompatible function references, missing evidence, direct-call
result context, conflicting operands, constraint violations, preserved uint8
default bounds, unproved symbolic function values and empty/mixed rest evidence.
The compiler memory corpus contains the valid five-file graph, an additional
literal-context program and these 18 normal failures. Invalid native programs
are never compiled or executed. Strict freestanding output still rejects
unresolved generics and owning arrays.

Legacy declaration checks retain prior generic/default/rest boundaries.
Obsolete negative fixtures are updated to require a genuinely invalid case:
missing a required first value despite retained defaults, attempting an ordinary
Array function annotation on a saved rest declaration, and conflicting rest
values after a partial prefix. Positive controls explicitly admit the supported
const aliases and partially specified rest call. This does not weaken constraint,
copyability or native public signature checks.

## Verification policy

A fresh source-built Kenbi precedes C++ compilation. Static-only positive
controls must detect double-free, unchecked indexing and uninitialized reads.
Every frontend and integration unit requires ownership, bounds and initialization
file-wide, zero findings and no unsafe vouches. Modeled function counts are not
allocation counts or proofs of all possible paths.

Generated programs run selected Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan
and full Valgrind checks. Compiler checks compare exact baseline KIR or diagnostics
under ASan/UBSan and full Valgrind. Invalid sources must exit normally with status
1. Full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99`. ASan integrated leak detection
is disabled; LSan requires an independent usable control. Skipped controls
receive no leak-free credit. No concurrent workload or TSan result is added.

## Executed results

Accepted results span focused batches. The final runtime batch passes the
main matrix, owning-value composition and algorithm regressions in **203.259s**.
The explicit-two-type/legacy batch passes in **108.840s**. The C++ frontend
compiler-memory group, effects, CLI, scalar clients and rejection checks retain
their passing results below. The earlier grouped invocations are not counted
as all-pass package runs: validation exposed conflicting static/instance test
members, missing generic callback copy/null proofs and obsolete rejection
fixtures. Those fixtures now retain the established restrictions. A generated
generic algorithm indexing diagnostic was resolved through iterator emission;
its final runtime comparisons run with all mandatory checks enabled. No C++
frontend production source changed between the accepted compiler and runtime
batches. The entire repository suite was not rerun.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 64 pairs × twelve families, six arrays/eight values/two metrics each | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 38.86s |
| Owning records, callbacks, result context on references and saved receiver deduction | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 9.87s |
| 1,024 old algorithm rows × twelve families | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 51.41s |
| 128 empty/nonempty effect rows × nine algorithms | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 11.55s |
| Partial call/rest/optional producer traces | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 244.77s, including the first ordinary frontend build |
| Owning-string/uint16 explicit prefix and inferred unsigned operand | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 6.26s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 5.94s |
| Separate C++/scalar C ABI clients, 64 × two values | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 5.21s |
| 18 invalid programs, typed-literal and freestanding controls | Normal checking without invalid native output | 0.06s |
| Existing generic/default/rest declaration regressions | Positive/negative source and transport checks | 0.58s |
| Compiler, 20 project graphs | ASan/UBSan and full Valgrind | 257.77s |

The algorithm value regression compares **49,152 complete arrays** and
**98,304 scalar/string results**, plus **3,072 callback/capture arrays**, per
executed mode. Effect checks compare **1,152 traces**. Forward/reverse callback
indices, reductions, empty defaults, short circuits, discarded calls, captures
and bool proxy values agree with the existing handwritten Go model. Input
variables in those native harnesses are explicitly initialized, and ownership,
bounds and initialization are all file-wide.

All **20 ASan/UBSan** and **20 full Valgrind** compiler cases match normal
baseline KIR or diagnostics. Invalid sources exit with status 1. The ASan group
takes **227.47s**, including a fresh instrumented frontend build, and Valgrind
**30.06s**. All executed native memory checks pass with no reported errors.
Five accepted LSan groups skip after independent ptrace controls; no LSan
leak-free credit is assigned. Group times include checking and compilation,
not just application runtime.

Fresh current-source Kenbi checks **166 translation units / 552 reported
function-name entries**, with ownership, bounds and initialization `mode=file`,
no findings and no unsafe vouches. The dynamic algorithm KIR validation/staging
tests pass in **0.007s**. Progress/evidence/generated-document checks pass in
**15.861s**, and source compiler/CLI tests also pass. Scoped Go vet passes for
KIR, reporting and the source drivers.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Checker revision observed at source revalidation:
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. All **21** current Nim/nimble CLI
files, including working-tree contents, match the copied source-built checker.
The CLI source inventory is unchanged from the earlier recorded inventory;
commit identity alone is not used to establish recency.

The ordinary frontend snapshot matches all **296** current C++ source/header
files. A fresh whole-frontend gate precedes reuse, with matching source,
compiler, flags and binary hashes. Instrumented builds never reuse the ordinary
executable. Inventory hashes use sorted project-relative paths and SHA256
values as sorted, two-space JSON without a trailing newline.

Production frontend changes are in `check.cpp`, `generic_argument_context.cpp`,
`generic_argument_context.hpp`, `type_parameter_defaults.cpp`,
`type_parameter_defaults.hpp`, `generic_function_values.cpp` and
`generic_bound_methods.cpp`. The related iterator lowering is in
`kir/dynamic_algorithms_emit.go`; no KIR schema change is introduced.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `1f125ecbb793fc4d2a74581819a101f48702fb3481261bf608e35de4538e74c0` |
| Frontend source inventory | `7dd889ead141c569aaf8d22d8908f1876bf705f7f897b9ced624b023f8b77c41` |
| Ordinary frontend executable | `a19405c10cea14a24b5a0bb3af9719887939721318308950587747b16827618d` |
| Dynamic algorithm iterator emitter | `9e92032a6be6eacb5d3580a6c90fe07f2885bfeeb62aecb1e4cb850ffbfff081` |

## Progress accounting

Source goals remain **2 supported / 46 partial / 0 pending**, with **48/48**
having usable scope and **2/48** fully supported. Selected low-level correspondence
remains **6 supported / 22 partial / 9 pending**, with **28/37** having usable
scope; all **18** managed families remain partial. Generic/function/callable/
method/rest/container/module scopes expand without changing goal statuses or
denominators. The version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These checklists are not complete C++/TS/npm coverage or remaining-effort estimates.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendPartialTypes.*$' -count=1 -v -timeout=25m
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable,
Nim cache, ordinary frontend snapshot, Go build cache, source/KIR/C++ probes,
manifests and temporary logs were removed: **3,399 files / 499,574,163 logical
bytes**. The locator was also removed. Per-test generated programs and compiler
directories are cleaned by the harness; no persistent application/compiler
cache is introduced.
