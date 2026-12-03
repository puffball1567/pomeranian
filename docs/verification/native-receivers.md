# Native receiver qualifier verification

Run date: 2026-11-18 (JST).
See the [receiver contract](../cpp-native-receivers.md) and
[public example](../../examples/native-receivers/main.kirsrc).

## Executed behavior

Native method contracts preserve `&`, `const &`, `&&` and `const &&` member
identity. Lvalue calls borrow the inline owner; rvalue calls consume it. Checked
source forwarding infers consumption across helper calls. Clang header discovery
extracts the qualifier and selects overloads using explicit constness/qualifier
filters. Native method-pointer casts verify exact signature identity.

The typed matrix performs **1,550 input observations × eleven payload types ×
eleven complete values = 187,550 values per working mode**. Payloads are bool,
eight fixed-width integers, float32 and float64. Every read/update/consuming
result, four overload tags and live/create/release counters match the independent
handwritten Go observations. Floating comparisons preserve all bits, including
signed zero and NaN payloads. Each evaluation leaves zero live logical resources,
four created and four released. Observations are not necessarily distinct inputs.

The complete matrix passes **Clang O0, Clang O2, GCC, ASan/UBSan and full
Valgrind**. Ordinary comparison modes also use UBSan. LSan's runtime control
reports ptrace incompatibility; its skipped variant supplies no leak evidence.
The working leak check is full Valgrind with every leak kind and error exit 99.
ASan uses non-PIE, DWARF4, fatal findings and `detect_leaks=0`.

Four valid compositions exercise consuming temporaries, reinitialization after
consumption, both returning branches and multi-helper forwarding, including
renamed imports. A discovered ordinary native class exercises four exact
receiver overloads through a separate source module. The public CLI example
returns `42`. Each composition runs in all five working modes.

Eight invalid programs reject direct/forwarded use after consumption, repeated
const-rvalue consumption, readonly mutation, conflicting receiver/argument
aliases, saved native function references and invalid branch joins. Three wrong
native qualifier catalogs reject through Kenbi's Clang parse before any native
compilation/execution of those invalid adapters. Discovery additionally rejects
ambiguous qualifier omission, volatile/throwing methods, qualifiers on free or
constructor selections and malformed qualifiers. Rejected programs never run;
there are no intentional runtime crashes or exhaustion tests.

## Lifetime and cost

A separate probe compares **1,024 evaluations / 11,264 complete values** with
handwritten C++ calls and handwritten Go checksum **11774158139936142211**.
Both C++ paths report **zero operator-new calls** in all five working modes.
The probe checks exact overload selection, values and balanced resource cleanup.
This establishes the bounded probe's allocation cost, not general allocation-
free behavior or a runtime speedup for arbitrary native libraries.

The generated owner, allocation policy and reference-count policy are unchanged.
The rvalue wrapper owns its receiver by value, calls the actual native member
on `std::move(owner.get())` and automatically destroys that owner. A native move
can still perform class-defined work. No extra wrapper allocation or hidden
clone is introduced. The C++ frontend implementation itself is unchanged in
this increment; runtime sanitizer checks concern generated code.

The final public example returns `42` in ordinary Clang O2 and ASan/UBSan.
An unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O allocation.

## Kenbi and reproducibility

A fresh, unmodified sibling-source Kenbi release build runs before native
compilation. Static-only double-free, unchecked-index and uninitialized-read
controls detect their defects. All **208 implementation translation units /
652 reported function-name entries** pass file-wide ownership, bounds and
initialization checks without unchecked names, findings or unsafe vouches.
Implementation `memoryFunctions=0` and `verified=0` are modeled-operation
counters, not counts of all functions or memory accesses.

The public generated example reports **37 function-name entries / six modeled
memory functions / six verified**, with the three mandatory axes file-wide and
no findings or unsafe vouches. Lock and tagged-union checking are off in this
profile; those properties are not claimed as verified.

Digest convention: sorted relative UTF-8 filename, NUL, complete file bytes,
NUL, hashed with SHA-256. Frontend files include `.cpp`/`.hpp`; Go inventories
exclude test files. Checker names use `src/` plus the package manifest;
checksums names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `9e521c6d95b6265fb0b1d6b80a5eb22a3b801b8474f5d00b52f86c2a0af2028f` |
| KIR production Go | 294 | `670d80ff6f66138ba1cc5c1e64f95d716d27e31d390bc9cb805bffa8c54f463b` |
| C++ binding production Go | 15 | `0fae9895474e6c5600eca1bebfd265314287aefd9fdfcfbbb083ae8fe0781bcd` |
| Unmodified Kenbi snapshot | 22 | `28facde9f817314d7867e34fc317b69bd01aadeac3353b13f8c647d78ef552f1` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi binary SHA-256: `2e67677327e4f524319850bd1093a134b8b7bc4844c50bd8e742164f7902d3c5`.
It was built using Nim 2.2.10 and `-d:release`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64,
Valgrind 3.18.1. These runs do not establish other platform/ABI profiles.
The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is `4e2d9e5c94916e597b72c33ede06e103f44a12619bbcca57c3390511a9ecb1d0`;
compiler binary SHA-256 is `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Frontend reuse validates source, compiler, flags and binary hashes.

## Regression and accounting

Across focused batches, **seven new source groups / eleven distinct selected
source and native-regression groups** pass. All **43 selected KIR groups** pass,
including qualifier transport/ownership guards and native/template regressions.
Full package checks pass for cppbindings, sourcecompiler, sourcecli, the Hakuryu
CLI and coverage-report. Selected six-package `go vet` passes, including KIR.
These are focused results, not a claim that every repository test ran.

The initial module fixture omitted the required `.kirsrc` import suffix. After
correcting that fixture, its focused rerun passes a fresh static gate and all
five native modes. The wider initial batch therefore is not recorded as one
clean monolithic run.

The source plan remains **2 closed / 46 partial / 0 pending of 48**.
The selected low-level correspondence remains **6 closed / 22 partial / 9 pending
of 37**, with **28/37 usable scopes (75.7%)**. Managed API rows remain **0 closed /
18 partial / 0 pending of 18**. Native receiver qualifiers expand a partial
native-class scope. They do not complete general source references, raw pointers,
rvalue-reference arguments, inherited discovery or native reference-valued
results. These work-list counts are neither C++ grammar coverage nor whole-
language completion.

After preparing a fresh checker and isolated temporary/cache directories:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeReceiver'
```

Set `KIR_KENBI` to that checker; the harness performs its static gate before
native builds. Binding package regressions use `go test ./internal/cppbindings`.

Task-local temporary files and caches were removed after verification.
Unique allocated storage removed: **438,996,992 bytes**, counted once per
filesystem device/inode using allocated blocks × 512.
