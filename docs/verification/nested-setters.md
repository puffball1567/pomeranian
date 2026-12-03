# Nested value-class setter writes

A later [static setter increment](class-static-setters.md) adds class-qualified
writes; static-setter exclusions below describe this report's original scope.

Run date: 2026-11-16. [Language contract](../cpp-class-setters.md).

Setter writes now traverse writable record/class fields, fixed arrays and
positional tuples. This includes ordinary assignment, numeric compound updates,
increment/decrement statements and conditional logical assignment. The selected
receiver remains a value snapshot; the updated class is written back to the
checked original storage path. Saved containers and bound methods retain their
old values.

`frontend/cpp/nested_class_setters.cpp` owns path validation and staging, separate
from the direct setter implementation. Prefix field writes use the existing
readonly policy. Tuple selectors normalize to checked positional fields;
fixed-array selectors preserve normal index type/bounds checks. Each source
index expression is evaluated once in left-to-right order. A private mutable
receiver then uses the existing direct setter lowering, followed by ordinary
typed storage writeback. KIR's schema and production Go backend are unchanged.

## Workloads

| Permanent test | Workload |
| --- | --- |
| `TestCPPFrontendNestedSetterPreflight` | Frontend/KIR/C++ emission validation for every positive matrix, scalar probe and executable composition before instrumented compiler builds |
| `TestCPPFrontendNestedSetters` | 1,550 seeds × twelve typed profiles × ten values = 186,000 observed values per working configuration; canonical KIR roundtrip |
| `TestCPPFrontendNestedSetterShapes` | Thirteen executable compositions, including managed payloads, ownership, nested aliases, conditional writes and native evaluation traces |
| `TestCPPFrontendNestedSetterRejections` | Seventeen invalid programs: fifteen frontend errors and two downstream ownership rejections |
| `TestCPPFrontendNestedSetterCompilerMemory` | Thirty-two compiler graphs: fifteen valid, fifteen frontend-invalid and two downstream-invalid |
| `TestCPPFrontendNestedSetterAllocations` | 1,024 scalar evaluations × eight values = 8,192 observations; independent Go checksum and per-evaluation allocation/release counters |

The typed matrix covers eight fixed-width integers, boolean, float32, float64
and owning string. It traverses a nested record containing a two-cell fixed
array and a heterogeneous positional tuple. Dynamic valid array selectors and
quoted property names choose reached writes. The oracle uses independently
written generic Go structs, typed field assignment, copied outer containers
and an explicitly captured receiver value. Ten complete observations compare
old containers, saved bound methods, intermediate updates and final values.
Floating snapshots compare exact raw bits, including NaNs and signed zeros;
owning strings compare complete encoded bytes.

The input corpus retains thirteen boundary seeds, 1,025 consecutive seeds and
512 deterministic random seeds. Counts describe executed observations rather
than unique inputs or exhaustive enumeration. The reference implementation
does not reuse emitted C++ or a generated evaluator.

Compositions cover setter-on-`this` nesting, custom setter transformations,
borrowed Box parameters, consumed bounded-owner slot reuse, owning records,
dynamic string-array payloads, nullable callbacks, logical assignment and
source type aliases. Containing move-only records exercise borrowing a sibling Box field while updating the copyable class field.
Downstream rejections preserve the existing named-record partial-move guard
and forbid reusing a separate Box after a consuming setter call.

The native two-dimensional update probe requires exactly `12345`: first index,
second index, getter, RHS and setter. The logical probe requires `12` for a
skipped update and `1234` for a reached one: index/getter always run once;
RHS/setter only run when required. Invalid runtime bounds are not executed.

Negative programs check const roots, readonly parent fields, readonly method
receivers, getter-result prefixes, wrong property/index types, constant invalid
array bounds, dynamic tuple positions, unsupported dynamic-array indexing,
unreadable setter-only updates and writes through a property result. No invalid
program is run; each rejection must retain a normal diagnostic/error exit.

## Memory and checker policy

Kenbi gates the complete frontend before compilation with file-wide ownership,
bounds and initialization. Static controls must detect double-free, unvalidated
indexing and uninitialized reads without executing those invalid functions.
Generated workloads have separate gates. No finding suppression, unsafe vouch
or reduced mandatory axis is used.

Runtime comparisons use Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and
full Valgrind. An independently built ASan/UBSan frontend and ordinary frontend
must produce byte-identical KIR or diagnostics. Full Valgrind checks all normal
and rejection inputs. Non-PIE sanitizer binaries and DWARF4 debug information
follow the permanent harness policy.

The scalar probe compares an independent Go checksum over all 8,192 observed
values and requires zero evaluation allocation/release under ordinary and
sanitizer builds. Its Valgrind variant retains the exact workload/checksum while
omitting allocator-counter assertions because Valgrind interposes new/delete.
The allocation claim applies to the scalar body; owning payloads retain their
normal costs.

## Executed results

The **186,000-value** handwritten-Go comparison passed Clang O0/O2 UBSan,
GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (**18.94s**). Floating copy
bits and complete owning strings matched. The scalar probe passed all five
working configurations (**7.58s**), with Go checksum **6317198506624993155**
and zero evaluation allocation/release.

All **thirteen executable compositions** passed Clang O0/O2 UBSan,
ASan/UBSan and full Valgrind (**67.46s**). All **seventeen stage-specific
invalid programs** remained rejected (**0.12s**). The positive preflight
passed every final source graph (**1.52s**).

All **32 compiler graphs** passed an independently built ASan/UBSan frontend
(**302.52s**, including the build) and full Valgrind (**68.18s**). The
compiler-memory group passed in **371.12s**, preserving exact ordinary KIR
or diagnostics. Fifteen inputs produce normal frontend rejections; the two
downstream-invalid programs retain accepted frontend transport and are rejected
separately by KIR validation.

The final **fifteen-group** source batch passed in **706.293s**, including a
fresh complete frontend Kenbi gate and verified ordinary snapshot reuse.
Existing direct setters, thirteen setter compositions and twenty-seven setter
rejections passed. The existing 267,102-value compound-update Go comparison,
its seventeen rejection cases, the record-write and record-logical Go
comparisons (203 inputs each), and tuple-write/value-effect regressions also
passed. The tuple matrix checks 512 input pairs × twelve profiles × ten values.
These are targeted results rather than a complete repository regression run.

Kenbi checked **198 translation units / 628 reported function-name entries**
with file-wide ownership, bounds and initialization, zero findings and zero
unsafe vouches. Legacy `memoryFunctions` / `verified` counts are zero;
affirmative scope metadata and static controls establish active checking.

The CLI example prints `42` and exits zero under Clang O2 ASan/UBSan,
UBSan alone and ordinary non-PIE compilation. Its separate three-axis Kenbi
gate covers **25 function-name entries**, with zero findings and unsafe vouches.
Full Valgrind reports **zero errors, 2 allocations / 2 frees and zero bytes /
blocks remaining at exit**.

LSan positive controls report the environment's ptrace incompatibility. These
skips provide **no leak-free evidence**. ASan uses `detect_leaks=0`, and full
Valgrind supplies the working independent leak checks.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed.
The progress documents were regenerated after the final catalog changes, and
the coverage-report package passed again (**19.708s**). Production `go vet`
passed for these packages and KIR. Durations include compilation where
applicable and are not runtime benchmarks.

The initial preflight exposed an attempted named-record partial owner move.
That operation retains the existing KIR restriction and is now an explicit
downstream negative case. The supported containing-owner composition keeps
the sibling stably borrowed; independent owner arguments may still be consumed.
The initial preflight had an overall failure status and is not counted as an
all-pass run.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NestedSetter|ClassSetters$|ClassSetter(Shapes|Rejections)$|SetterUpdates$|SetterUpdateRejections$|RecordWritesDifferential$|RecordLogicalDifferential$|TupleWrites(Effects)?$)' \
  -count=1 -timeout=40m
```

The [example](../../examples/nested-setters.kirsrc) computes `42` and preserves
an earlier copied container. Prefixes must be writable value storage rooted
in an initialized mutable binding. This does not add mutable references through
getters, dynamic-array lvalues, static setters, inheritance or native public
class ABI. Ordinary ownership checks remain in force for containing owner
records and resource arguments. Extracting an owner field from a named record
by partial move remains outside the current KIR ownership profile.

The original 48-goal source plan remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The native correspondence work
list remains **6 complete / 22 partial / 9 pending** of 37; all eighteen managed
API goals remain partial. This broadens existing partial goals. These inventories
are not whole-language completion or exhaustive C++ syntax coverage.

## Source provenance

Kenbi was rebuilt from captured working-tree sources based on HEAD
`348886e40bad226bf2546c652a4afe562056473c`, including 0.1.2 package metadata.
Its 22-file canonical source manifest SHA-256 is
`da54fcfc707bcd6865cba5db07bd9dd1fe4273c88b59d9fce0ee758607ad14c4`.
The eight-file checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifests map relative filenames to file SHA-256 values in UTF-8
JSON with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend `.cpp` / `.hpp` | 359 | `420f287b2a1572ac13e29934eaa82081d20fa169061f35ba7c6da6d8d6d2fc75` |
| Flat production KIR `.go`, excluding tests | 277 | `44ab4a78031f6c4e02fc94f062ba42d81edc6e9948f55abd8cfe2ed0f8cd6573` |

The ordinary frontend snapshot matches the current source inventory. Its binary
SHA-256 is `918ec7cfd51d11adeef80e20e6f76286fd67de705cf7b5e9ce1ff09601d21f0a`.
Snapshot checks establish source/compiler/flags/binary integrity, not artifact
authenticity. The instrumented compiler is built independently. Toolchain:
Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Temporary-file cleanup

After all checker, compiler and test sessions finished, the exact task-owned
temporary root was removed, including checker/dependency copies, Nim/Go
caches, ordinary/instrumented frontend binaries, the snapshot, generated
programs and raw logs. Removed allocated storage: **303.4 MiB** (unique
inodes). Permanent implementation, tests, example and reports remain in the
project. Unrelated temporary files were left untouched.
