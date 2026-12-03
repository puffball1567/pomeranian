# Native C++ class-template verification

Run date: 2026-11-18 (JST). See the [language contract](../cpp-native-class-templates.md),
[public example](../../examples/native-class-templates/main.kirsrc) and
[low-level priorities](../low-level-work-plan.md).

## Executed scope

Structured native class-template arguments pass through source parsing, forward
aliases, binding preludes, canonical KIR types and C++ emission. C++ instantiates
the class and checks constructor traits and exact member-pointer signatures.
Explicit empty argument lists retain `Name<>` separately from ordinary `Name`.

The scalar matrix covers bool, eight fixed-width integers, float32 and float64:
**1,550 input observations × eleven payload types × eight complete values =
136,400 values per working mode**. Every result matches an independent
handwritten Go model. Floating values compare full bits; integers and bools
compare complete values. The results include reads, mutations, const-reference
exchange arguments, the full-width template tag and exact native live/create/
release counts. Counts are observations, not necessarily distinct inputs.

All values match in **Clang O0, Clang O2, GCC, ASan/UBSan and full Valgrind**.
Ordinary comparison modes also enable UBSan. LSan's runtime positive control
reports ptrace incompatibility; its skipped variants provide no leak evidence.
Valgrind provides the working leak check.

Six executable compositions cover explicit parameter types, forward aliases,
radix-normalized boundary constants, defaulted empty lists, string type arguments
and nested fixed string arrays. They return `42` in all five working modes.
Direct scoped-enum type arguments additionally have KIR identity, header and
profile-guard tests; this is not a native enum-template runtime matrix.

Sixteen invalid source programs reject unsupported type arguments, out-of-range
or nonliteral constants, excessive argument counts, use after move, readonly
mutation, mismatched specializations and unresolved generic type arguments.
Three additional invalid native instantiations reject throwing moves, throwing
construction and wrong template arity through Kenbi's Clang parse. Rejected
native programs are never subsequently compiled or executed.

A real `std::array<uint16, 4>` specialization constructs, queries size/emptiness
and transfers ownership in all five modes. Underlying C++ copyability is now
accepted; the language wrapper remains noncopyable and transferring it invalidates
the old source binding. Legacy discovery/signature tests now accept copyable
native classes, including a method transporting a scoped enum.

## Lifetime and allocation evidence

A counted probe performs **1,024 evaluations / 8,192 complete result values**.
Generated operations match an independent handwritten C++ class-template path
value for value and handwritten Go checksum **2833173910837786499**. Both native
paths report **zero operator-new calls**. This establishes the bounded probe's
wrapper cost, not allocation-free behavior for arbitrary imported class bodies
or a general runtime-speed claim.

The compiler-memory workload checks **22 valid/invalid graphs** using an
independently built ASan/UBSan frontend and full Valgrind on the ordinary
frontend. Both reproduce baseline transport and rejection diagnostics byte for
byte. Invalid source graphs never execute. ASan uses non-PIE, DWARF4, fatal
findings and `detect_leaks=0`. Valgrind checks every leak kind with full leak
checking and error exit 99. No exhaustion or deliberate runtime crash is used.

The final public example returns `42` in Clang O2 and ASan/UBSan. An unsuppressed
full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals, including runtime/I/O allocations. The
example is fixed-capacity RAM storage, not an MMIO or freestanding/WCET test.

## Kenbi and provenance

A fresh, unmodified release build of the sibling Kenbi source checks C++ before
native compilation. Static-only double-free, unchecked-index and uninitialized-
read controls must detect their defects. All **208 implementation translation
units / 652 reported function-name entries** pass file-wide ownership, bounds
and initialization checks with no unchecked names, findings or unsafe vouches.
Implementation `memoryFunctions=0` and `verified=0` are modeled-operation counters;
they do not count all implementation functions or memory accesses.

The final example reports **35 function-name entries / six modeled memory
functions / six verified**, with the three mandatory axes file-wide and no
findings or unsafe vouches. Locks and tagged-union axes are off in this profile;
those properties are not claimed as verified.

Digest convention: sort relative filenames; hash each UTF-8 filename, NUL,
complete file bytes and NUL with SHA-256. The frontend inventory includes `.cpp`
and `.hpp`; KIR includes production `.go`. Captured checker sources and its
package manifest exclude the separately recorded dependency.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `9e521c6d95b6265fb0b1d6b80a5eb22a3b801b8474f5d00b52f86c2a0af2028f` |
| KIR production Go | 293 | `4fd11b73a0aa19b34f687fd0e59a1b5c3c98bb344bf8e410813a0b9b9247b4a3` |
| Unmodified Kenbi snapshot | 22 | `0821c3302943b06b4de9ed2c41e8daca48f906701b6d88366975a5ef8b51e2dd` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi binary SHA-256: `1386ad0e45a7216e311bdf69ef17a22248cbff874b7e7b7752bffda895d73684`.
It was built with Nim 2.2.10 and `-d:release`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.
The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Frontend binary SHA-256: `4e2d9e5c94916e597b72c33ede06e103f44a12619bbcca57c3390511a9ecb1d0`.
Compiler binary SHA-256: `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Ordinary frontend reuse validates source/compiler/flags/binary hashes;
instrumented builds are independent. CMake's configured compile database
contains all 208 implementation units exactly once. This verifies inventory
parity, not a separate full CMake release build.

## Regression and progress accounting

Across focused batches, **nine new source groups / thirteen distinct selected
source and native-regression groups** pass, together with **51 selected KIR
groups**. The initial wider batch found misleading indentation in the allocation
probe under GCC; the corrected probe passes its focused rerun in all five modes.
Removing the unnecessary native-copyability rejection required updating legacy
class/enum-discovery expectations; affected full binding-package and native
signature regressions pass after those expectations were corrected.

Full package checks pass for cppbindings, sourcecompiler, sourcecli, the Hakuryu
CLI and coverage-report. Selected six-package `go vet` passes, including KIR.
These are focused regression results, not a claim that every repository test ran.

The source capability plan remains **2 closed / 46 partial / 0 pending of 48**.
The selected low-level correspondence remains **6 closed / 22 partial / 9 pending
of 37**; its usable reach is **28/37 (75.7%)**. Managed API rows remain **0 closed /
18 partial / 0 pending of 18**. This increment expands the partial native-class
and template scopes; it does not complete general references, raw pointers,
inheritance, class-template discovery or manual verified regions. These work-list
counts are neither C++ grammar coverage nor overall language completion.

To reproduce the new source groups after preparing a fresh checker and
isolated temporary/cache directories:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeClassTemplate'
```

Set `KIR_KENBI` to the freshly built checker. The harness runs its mandatory
static gate before building the frontend or generated native programs.

Task-local temporary files and caches were removed after verification.
Unique allocated storage removed: **862,162,944 bytes** (counted once per
filesystem device/inode using allocated blocks × 512).
