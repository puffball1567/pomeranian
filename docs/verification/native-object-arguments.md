# Native object reference argument verification

Run date: 2026-11-19 (JST). See the [argument contract](../cpp-native-object-arguments.md),
[compiler architecture](../compiler-architecture.md) and
[public example](../../examples/native-object-arguments/main.kirsrc).

## Accepted behavior and independent comparisons

Native class `const T&`/`T&` arguments retain exact identity in free/static calls,
constructors, factories and instance methods. Their KIR modes infer read-only or
exclusive mutable borrowing through source helpers. Scalar const-reference
arguments keep the existing independent snapshot semantics.

The workload checks **1,550 observations × eleven payload types × seventeen
complete values = 289,850 values per working mode**. Payloads are bool, eight
fixed-width integers, float32 and float64. Nine payload results, four native
identity comparisons and four live/create/release/move counters match an
independent handwritten Go model. Floats compare complete bits, including signed
zero and NaN payloads. Observations are not necessarily distinct inputs.

Every evaluation leaves zero live logical resources, five created and five
released, with **zero native moves**. Deleting native copy constructors prevents
an unnoticed copy-based reference adapter. Identity checks distinguish two
owners and repeated const borrows of the same owner.

All complete values match in **Clang O0, Clang O2, GCC, ASan/UBSan and full
Valgrind**. Ordinary comparison modes also use UBSan. LSan's positive runtime
control reports ptrace incompatibility; skipped variants provide no leak evidence.
The working leak check is full Valgrind with every leak kind and error exit 99.
ASan uses non-PIE, DWARF4, fatal findings and `detect_leaks=0`.

Four additional compositions exercise borrowed temporaries, an independent
snapshot constructed from a temporary, clone independence and replacement.
Header-discovered reference calls compose through separate source modules.
The public CLI example returns `42`. All compositions run in all five working
modes.

Ten invalid source programs reject readonly mutation directly and through helpers,
conflicting aliases, use after movement and saved native reference-call function
values. Three invalid native catalogs reject free/member constness mismatches
and wrong class argument identity through Kenbi's Clang parse. Invalid adapters
are never subsequently compiled or executed. No exhaustion or intentional runtime
crash workload is used.

Discovery tests cover ordinary complete classes, mutable and const-reference
aliases, aliases to const classes in another namespace, constructors and owner-
valued results with class arguments. Value/rvalue/volatile class arguments,
mutable scalar references and missing non-retention promises reject.

## Runtime cost and lifetime

A separate **1,024-evaluation / 17,408-complete-value** workload matches handwritten
C++ operations and handwritten Go checksum **12206777228616784771**. Both paths
report **zero operator-new calls and zero native moves** in all five working
modes. Five logical resources are created and released per evaluation. These
bounds describe this probe, not arbitrary imported class bodies or runtime speed.

The final public example returns `42` under Clang O2 and ASan/UBSan. An
unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O allocation.

## Maintenance and regression boundaries

Native type identity, contract validation, argument planning, call emission and
the emitted owner runtime now have separate cohesive modules. Alias resolution
retains lexical scope in a small value object. This is covered by ordinary alias,
constructor, owner-result, native-owner and receiver-qualifier regressions.
The C++ parser/checker and serialized type encoding are unchanged by this
increment. Canonical KIR transport and independent resolved catalog copies retain
their existing contracts.

All **seven new source groups / thirteen selected source and native-regression
groups** pass in one focused native batch. All **49 selected KIR groups** pass.
Cppbindings, sourcecompiler, sourcecli and Hakuryu CLI package tests pass.
Coverage-report package tests and selected six-package `go vet` also pass. The
initial progress-report check rejected backend implementation paths attributed
to source rows; the metadata was corrected while preserving end-to-end source
evidence and all denominators. Source credit does not follow from backend-only
implementation files.
These are focused results, not a claim that every repository test ran.

## Kenbi and provenance

A fresh, unmodified sibling-source Kenbi release build gates native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. All **208 implementation translation units / 652 reported
function-name entries** pass file-wide ownership, bounds and initialization
checking without unchecked names, findings or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts
of all functions or memory accesses. Lock/tagged-union checking are off in this
profile; those properties are not claimed as verified.

The public example reports **40 function-name entries / six modeled memory
functions / six verified**, with the three mandatory axes file-wide, no findings
and no unsafe vouches. Reviewed native contracts remain explicit; declaration
extraction does not invent safety proofs.

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL using SHA-256. Frontend inventories include `.cpp`
and `.hpp`; Go inventories exclude tests. Checker names use `src/` and its
package manifest; checksums names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `9e521c6d95b6265fb0b1d6b80a5eb22a3b801b8474f5d00b52f86c2a0af2028f` |
| KIR production Go | 300 | `f1a5bf2386eb80df55741dc8339bd8f2e13926a2a72a4ca28082e523f9686282` |
| C++ binding production Go | 18 | `11ed9c384801c8882e1b7b2618cac816a835a323dc0eb40850a32f5af1336da8` |
| Unmodified Kenbi snapshot | 22 | `28facde9f817314d7867e34fc317b69bd01aadeac3353b13f8c647d78ef552f1` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi binary SHA-256: `a2460430d508834900bab3b4b089e7a4c52decaa1821c1b6f7f5cd60715f5251`.
It was built using Nim 2.2.10 and `-d:release`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.
These runs do not establish other platform/ABI profiles.

The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is `4e2d9e5c94916e597b72c33ede06e103f44a12619bbcca57c3390511a9ecb1d0`;
compiler binary SHA-256 is `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Source/compiler/flag/binary hashes are checked before snapshot reuse. Runtime
sanitizer evidence here concerns generated programs, not a new instrumented
frontend build.

## Progress accounting and reproduction

The source plan remains **2 closed / 46 partial / 0 pending of 48**. Selected
low-level correspondence remains **6 closed / 22 partial / 9 pending of 37**,
with **28/37 usable scopes (75.7%)**. Managed API rows remain **0 closed /
18 partial / 0 pending of 18**. This expands native function/class/borrowing
scopes without completing general source references, native owner value/rvalue
arguments, class-template discovery, raw pointers or public owner ABI. These
work-list counts are neither C++ grammar coverage nor language completion.

After preparing a fresh checker and isolated temporary/cache directories:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeObjectArgument'
```

Set `KIR_KENBI` to the fresh checker. The harness performs its static gate before
native builds. Binding package checks use `go test ./internal/cppbindings`.

Task-local temporary files and caches were removed after verification.
Unique allocated storage removed: **310,079,488 bytes**, counted once per
filesystem device/inode using allocated blocks × 512.
