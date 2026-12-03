# Generic method callback overload verification

Run date: 2026-11-18 (JST).
[Language and selection contract](../cpp-method-overload-inference.md).

## Executable scope

Immediate array callbacks select class/extension method groups containing
generics using receiver, element, optional int64 index and reduction-seed
evidence. Deduction is followed by exact specialized parameter matching.
Constraints, explicit prefixes and dependent defaults are checked per candidate.
Missing or ambiguous candidates reject; result context, declaration order and
generic/non-generic preference do not break ties.

Source class generic-method recognition covers both the initial parser marker
and the checked method metadata after overload symbols are assigned. Generic
groups can therefore be declared without losing their class-method identity.
Ordinary same-receiver generic member-call selection and saved overloaded
method values retain separate restrictions.

The typed workload adds nonmatching record-parameter alternatives to each of
the callback methods in the borrowed-inference matrix. It covers seventeen
algorithm families, fixed/dynamic arrays and twelve payload types: bool, eight
fixed-width integers, float32, float64 and strings. Every payload, array length,
search status, reduction result and receiver mutation counter is compared with
the existing independent handwritten generic Go oracle. Floats compare full
bits, including signed zeros and NaNs; strings compare every byte.

The Go model uses ordinary map/filter/fold loops, merges separate value runs
for constant comparison and caches keys before stable key sorting. Its counter
models every callback, including short-circuit and empty-input behavior. Expected
values are not derived from the compiler or generated C++.

The typed matrix checks **1,550 input observations × twelve payload types** and
**1,281,156 complete values per working mode**. All values match in **Clang O0,
Clang O2, GCC, ASan/UBSan and full Valgrind**. Ordinary Clang/GCC comparison modes
also use UBSan. LSan's runtime control reports ptrace incompatibility; skipped
LSan variants provide no leak evidence. The working leak check is full Valgrind.
Input observations include boundary, consecutive and deterministic random seeds;
observations may repeat and are not exhaustive or necessarily distinct.

Twelve executable compositions cover constraint-selected overloads, copy-value
classes and extension receivers, fixed/dynamic aggregate-pattern distinction,
separate accumulator/element types, explicit prefixes, dependent defaults,
once-evaluated receiver-mutating seeds, selection of a nongeneric candidate,
implicit default/seed policy and empty input. They also exercise a generic
extension group whose receiver alone selects an ordinary method call.

Three additional native probes select the float32/float64 candidate from an
integer/floating constraint group and the signed candidate from a signed/unsigned
index-constraint group. Four additional compatibility witnesses exercise retained
const-function defaults, inferred generic/nongeneric saved rest methods and a
fixed callback selected from a mixed generic-rest group. These seven probes
are separate from the 26 compiler-memory graphs.

Twelve invalid programs reject ambiguous equal or optional-index candidates,
generic/non-generic ties, failed constraints, incompatible seed types, explicit
default conflicts, readonly receiver mutation, owning callback results, ordinary
same-receiver generic group calls and unresolved saved overload values.
Ambiguity cases assert the ambiguity diagnostic, including when only one result
type would suit the desired array operation. Invalid programs never execute.

## Lifetime and allocations

The contract test requires **396 selected closed generic targets**, seventeen
borrowed operation families and preserved mutable NoConsume receiver slots.
Retained owning methods never escape as public function references. Input and
seed evaluation, final alias/liveness checks, bounded comparator sorting and
cached key invocation retain their existing transport. Selection introduces
neither a receiver clone nor a heap closure, reference count or KIR schema field.

The scalar workload performs **1,024 evaluations × 384 selected generic
callbacks = 393,216 invocations**. It compares 4,096 values by handwritten Go
checksum **6455217135430884227**, permits at most one payload allocation and one
extra simultaneously live payload per evaluation, and requires balanced
releases. Compiler elision is allowed. Valgrind repeats the checksum workload
with allocation-counter assertions disabled. This probes allocation growth,
not general allocation-free behavior or runtime speed.

The compiler memory workload contains **26 valid/invalid graphs**: two typed
and scalar programs, twelve valid compositions and twelve invalid programs.
An independently built ASan/UBSan frontend and full Valgrind on the ordinary
frontend must reproduce baseline transport and rejection diagnostics byte for
byte. KIR driver tests separately reject ownership failures that pass raw
frontend transport. ASan uses non-PIE, DWARF4, fatal findings and
`detect_leaks=0`. Valgrind uses full leak checking, every leak kind and error
exit 99. There is no allocator/stack exhaustion or intentional runtime crash
workload.

The CLI example returns `42` in ordinary Clang O2 and ASan/UBSan. A separate
unsuppressed full Valgrind run on the ordinary binary reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O allocations, not
callback-only counts. The example's generated Kenbi report has 49 function-name
entries / eight modeled memory functions / eight verified. All three mandatory
axes are file-wide, with no findings or unsafe vouches. That denominator belongs
to this example, not the compiler implementation.

## Kenbi and provenance

A fresh, unmodified Kenbi 0.1.3 release build checks C++ before compilation.
Static-only double-free, unchecked-index and uninitialized-read controls must
detect their defects. All **207 implementation translation units / 649 reported
function-name entries** have file-wide ownership, bounds and initialization
checking, no unchecked names, no findings and no unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters; they are
not counts of all implementation functions or memory accesses.

The updated checker reports a signed-index false positive on the existing CLI
argument loop. A static-only minimal reproduction and the arithmetic proof are
recorded [separately](kenbi-signed-cli-index.md). The equivalent explicit lower
bound passes without disabling checks or adding vouches. CLI regressions cover
normal width/data-model/library options, missing option values, unknown options
and duplicates. Generated native workloads are also checked before compilation.

Digest convention: sort relative filenames, then SHA-256 each UTF-8 filename,
NUL, complete file bytes and NUL. The frontend inventory includes `.cpp` and
`.hpp`; KIR includes production `.go`. Captured checker sources and its package
manifest exclude the separately recorded dependency.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 377 | `5eaf8b3b752da0b3e0e920d830a61f697bb727ec7edcdc0a7611f05fb797335e` |
| KIR production Go | 292 | `82a2b0d5a80a4ad517d8ae66a22993e8fc29c4613031b50949a107c5bdfdc73e` |
| Unmodified Kenbi snapshot | 22 | `921d839befa0d6d7bc6d1ccb4804707c250b5200832033809c6d84669e5fc321` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi binary SHA-256: `3213e2c0e5c0c04064fa277dadf518b11b5db8a23ff401e6ca9e8e95d69e9e83`.
It was built with Nim 2.2.10 and `-d:release`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64 and Valgrind 3.18.1.

The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is `97f260fad9c79d0eadb9a9061da5455ee24c2dd84263dfd93a6f6ebfe6f03521`;
the compiler binary SHA-256 is `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Ordinary reuse verifies source, compiler, flag and binary hashes; instrumented
builds are independent. CMake configured with Clang and includes all 207
implementation units exactly once. This is manifest/configuration parity,
not a separate full CMake release build.

Across the completed focused batches, all **eleven new source groups / 25
distinct selected source and regression groups** pass. The initial wider batch
found stale rejection expectations in two legacy groups; both affected groups
pass their focused rerun after the boundary cases were corrected. Four native
compatibility witnesses confirm the retained behaviors in all five working
modes. All **20 selected KIR groups** pass, including borrowed array/sort
transport, mutable-value borrow guards, generic snapshots and array contracts.

The coverage-report, sourcecompiler, sourcecli and Hakuryu CLI package tests
pass, together with selected five-package `go vet` checks (KIR and those four
packages). This is selected verification, not an unfiltered repository-wide
regression claim. Older generic-method rejection cases now invoke the still
unsupported ordinary group call, rather than rejecting an unused declaration;
duplicate-signature and export restrictions remain in force. Older saved-rest
rejections now test an explicit plain fixed-function annotation. The default-ABI
rejection now calls a function-pointer parameter with a missing argument, while
the known const binding's retained defaults have a positive execution witness.
No implementation guard is relaxed to satisfy those corrected expectations.

From the project root, with a matching current-source release-built checker:

```sh
KIR_KENBI=<release-built-kenbi> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(MethodOverloadInference.*|CLIArgumentBounds)$' \
  -timeout=40m -count=1 -v
```

The explicit package budget accommodates full instrumented frontend builds and
native workloads. Individual checker, compile and execution deadlines remain
enabled. Use task-local `TMPDIR` and `GOCACHE`, then remove them after recording
results.

The separate inventories remain source **2 complete / 46 partial / 0 pending
of 48**, selected low-level correspondence **6 complete / 22 partial / 9 pending
of 37**, and managed APIs **0 complete / 18 partial / 0 pending of 18**. This
extends usable scope within partial goals. Those inventories have unequal-sized
rows and do not measure C++ grammar coverage or overall language completion.

The task-local verification tree, including checker copies, ordinary and
instrumented binaries, CMake output, logs and Go/Nim caches, was deleted after
recording results. Allocated blocks were counted once per `(device, inode)`
using `st_blocks × 512`: **798,638,080 bytes (761.64 MiB)** across
3,713 unique entries were removed. No unrelated temporary files were deleted.
