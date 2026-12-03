# Integer-constrained Map generic verification

Date: 2026-11-08–09.

This checks the [generic integer key contract](../cpp-integer-map-generics.md).
The source frontend resolves key constraints and specializes both Map type
positions; KIR independently checks key declarations, integer bounds and
recursive value-copy proofs. Symbolic key framing retains the original
primitive and native enum encodings. Record template dependency discovery
includes key parameters. Default fixed/dynamic sorting uses the enclosing
function's integer proof rather than discarding it.

## Corpus

Four source modules define sixteen reusable generic operations, reexport them
and invoke the same definitions for all eight fixed-width integer key types.
The independent Go reference uses ordinary typed maps, slices and strings,
explicitly cloning tables to model the source language's value semantics.
It does not inspect emitted C++ or use KIR to compute expected values.

The main comparison has **64 input pairs × 320 observations**: forty per key
width. It covers typed function references, constrained forwarding,
inference, explicit arguments, dependent defaults, empty tables,
non-inserting lookup, missing string defaults, replacement/deletion,
last-duplicate replacement after integer narrowing, sorted dynamic key
snapshots and three-element fixed sorts. Entry construction, checked bulk
construction with length mismatch, merging, iteration while replacing the
source variable, nested Maps, arrays of Maps, boolean values and fixed arrays
of owning strings retain independent storage. Strings include embedded NUL
and heap-backed payloads dependent on the input words. Comparisons observe
exact expected string equality and lengths; they do not claim exhaustive
serialization of every payload. The transport sentinel is excluded.

Iteration observations use visit counts and byte totals rather than native
hash-table order. The two-key mutation loop has a two-visit guard. Signed
ordering, high unsigned words, wraparound and equal narrowed keys are covered
by the existing boundary/raw-word input pairs.

A separate generic-call fixture checks native operand trace **123413 / six
calls**, including construction's intermediate trace **1234 / four calls**.
The CLI example checks independent updates and signed key ordering and returns
42. These are ordinary success programs; no invalid native application is
executed.

Eighteen invalid source graphs cover unbounded/comparable/ordered/number/
floating key parameters, unproven value parameters, hidden storage, default
floating/ordered sorts, unrelated concrete key widths, inconsistent inference,
non-integer actual arguments, signedness constraints and undeclared key names.
The compiler memory corpus has **19 graphs**: that rejection set and the valid
four-module graph. Separate boundaries reject hosted Maps in freestanding
mode and private/generic container signatures in public library output.

KIR checks cover symbolic key framing, key scope, key/value substitution,
record template dependencies, canonical encode/decode, emitted native Map
specialization, retained Go rejection and hosted-memory enforcement. Key
proofs recurse through arrays, zero-length fixed storage, records, callable
signatures, expression types and phantom type arguments. Only integer,
signedInteger and unsignedInteger bounds admit default generic sorting;
ordered alone can include floating values and does not prove a total order.

Bulk construction uses paired const iterators after checking equal input
lengths. The [reduced static bounds report](kenbi-generic-map-bounds.md) records
the valid indexed form and checker limitation that motivated this form; no
unsafe vouch or disabled checking axis is used.

## Execution and memory checks

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Source-current Kenbi runs before compiling or executing native
programs. Positive static controls detect double-free, unchecked indexing and
uninitialized use without executing those invalid examples. The whole frontend
gate covers **165 translation units / 549 reported function-name entries**,
with ownership, bounds and initialization all `mode=file`, zero findings and
no unsafe vouches. Its zero modeled memory-function count is not a count of
allocations or a whole-program proof. Generated integration units require the
same three file-wide axes.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| Eight integer widths, 64 × 320 observations | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 123.59s |
| Six ordered native calls | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 8.89s |
| Source CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.21s |
| Eighteen invalid generic source graphs | Rejection before native output | 0.05s |
| Freestanding and two public ABI boundaries | Rejection before native output | 0.01s |
| Compiler, nineteen source graphs | ASan/UBSan and full Valgrind | 251.04s |

All **19 ASan/UBSan** and **19 Valgrind** compiler cases pass. The ASan group
includes a fresh instrumented frontend build and takes **223.63s**. Timings
include generation, static checking and compilation as applicable; none is an
application runtime benchmark. The successful compiler subgroup used the same
current C++ source as the final runtime batch; the earlier generated indexed
form was rejected by the static gate and replaced before the successful native
application checks. No rejected native application was executed.

Full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99`, with no reported error. ASan
halts on errors and disables its integrated leak detector. Both the new runtime
matrix and compiler corpus skip LSan after its independent control reports
ptrace incompatibility; neither is credited as leak-free under LSan. No native
concurrent workload or TSan result is introduced.

Focused KIR validation/emission tests pass in **4.205s** and their Go race run
in **12.175s**. Progress/evidence/document-consistency checks pass in **14.979s**;
source compiler and CLI tests pass in **0.097s** and **0.027s**. Scoped Go vet
passes for KIR, reporting and the source drivers.

The final runtime/regression batch passes **nine top-level groups** in
**1061.730s**, including the following current-iterator regressions:

| Existing workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| Bulk construction/merge: 192 seed/length tuples × 120 primitive key/value profiles, five complete associated tables and checked status | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind; four 30-profile batches | 563.82s |
| Sixteen operand-effect length pairs | Same five active modes | 13.84s |
| Reexported bulk module example | Same five active modes | 9.17s |
| Bulk compiler: 21 accepted/rejected raw inputs | ASan/UBSan and full Valgrind, 21 cases per tool | 220.85s |
| Primitive Map model: 566 inputs × seven observations | Clang O0/O2 + UBSan and GCC + UBSan | 9.72s |
| Same primitive Map model | ASan/UBSan and full Valgrind | 8.85s |

The full bulk group takes **808.52s**, including transport, rejection and compiler
checks. All four profile batches match complete key/value associations with the
handwritten Go model; boolean vector values and integer/boolean/string keys keep
their typed behavior. This is the regression evidence for the shared iterator
emitter, rather than a special path for generic integer keys. Nine LSan groups
in this final batch skip with the independent ptrace control; the separate new
generic compiler corpus has one further LSan skip. Skips are not success or
leak-free credit. The complete repository suite was not rerun.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendIntegerMapGenerics.*$' -count=1 -v -timeout=30m
```

Only ordinary frontend builds reuse a task-local snapshot after a fresh whole-
frontend gate. The snapshot checks current source, compiler, flags and binary
hashes. Instrumented frontend builds do not reuse that ordinary binary.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
Its **21-file** Nim/nimble CLI inventory, including working-tree contents,
matches the copied source-built checker. The ordinary frontend snapshot matches
all **295** current C++ source/header files. Inventory hashes use sorted
project-relative paths and SHA256 values as sorted, two-space JSON without a
trailing newline.

The ten-file KIR production inventory consists of `kir/map.go`, `kir/map_key.go`,
`kir/map_value_types.go`, `kir/scalar_types.go`, `kir/record_emit.go`,
`kir/array_sort.go`, `kir/validate_expression.go`, `kir/dynamic_sort_default.go`,
`kir/dynamic_collections.go` and `kir/map_bulk.go`.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `f42caae780f3a3a41f61d25fe52c755653a83f4e72b0dca2009f536c312b7d20` |
| Frontend source inventory | `57b1b907bbb3c3d0161c9b77bd796d83e55369274ae1aadfccc69df3efb4b619` |
| Ordinary frontend executable | `600c0dfd8e7ebb5698fe9fec7415b5e574612cccc8ba3a9fecc73f6950d6d779` |
| Ten-file KIR production inventory | `0ae88415291813a43067000b7eb5aeffce1adfee799bbba5b41e9234a4236695` |

## Progress accounting

The source capability inventory remains **2 supported / 46 partial / 0
pending**, with **48/48** having usable scope. Selected low-level C++
correspondence remains **6 supported / 22 partial / 9 pending** (**28/37**
usable); all **18** managed API families remain partial. Map, generic and
array acceptance scopes expand; no complete goal or denominator changes.
The version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These checklist counts are not percentages of the entire language, standard
library or remaining engineering effort.

Generic bool/string/native-enum key constraints, native container ABI,
bounded tables, allocation failure recovery and broad copy elimination remain
separate work. Earlier [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused run.

## Temporary artifact cleanup

After all test processes completed, the task-owned checker sources/executable,
Nim cache, ordinary frontend snapshot, Go build cache, static reductions,
source manifests and temporary logs were removed: **4,278 files /
557,811,988 logical bytes**. The locator was also removed. Per-test
compiler and generated-program directories are cleaned by the harness. No
persistent application/compiler cache is introduced.
