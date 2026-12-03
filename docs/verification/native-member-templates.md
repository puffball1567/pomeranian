# Explicit native member template verification

Run date: 2026-11-19 (JST). See the [feature contract](../cpp-native-member-templates.md),
[source example](../../examples/native-member-templates/main.kirsrc) and
[binding catalog](../../examples/native-member-templates/bindings.json).

## Accepted semantics and independent comparisons

Explicit concrete member-template bindings work through ordinary source imports,
checked KIR and exact specialized native member-pointer calls. The accepted
profiles include mutable/const lvalue and consuming mutable/const rvalue receivers,
typed integer/boolean constants, default trailing native template arguments,
scalar const-reference snapshots, borrowed/consuming native class arguments and
owner-valued results. Ordinary classes and existing closed class-template owners
both execute. String/nested fixed-string-array template type arguments also
instantiate through the value-only type profile.

The main matrix compares **1,550 observations × eleven payload types × thirteen
complete Go-modeled values = 221,650 values per working mode**. Payloads are bool,
eight fixed-width integers, float32 and float64. The handwritten Go model checks
nine full payload results, one constant tag and three logical resource counters.
Floating values compare complete bits, including signed zero and NaN payloads.
Observations are not necessarily distinct inputs. Another **17,050 native move
assertions per mode** are checked separately from the Go model.

Each evaluation creates/releases four logical resources through move-only,
unique_ptr-backed native owners, ends with zero live resources and records
**three native moves**. Explicit member selection must avoid a same-named
non-template overload that deliberately returns zero. Selected constant branches
and a defaulted trailing template parameter have distinct expected values.
Cloning, consuming a receiver into an independent clone, native owner argument
consumption and source helper borrowing compose in one workload.

A second **1,024-evaluation / 13,312-Go-value** probe matches the complete
handwritten C++ result and Go checksum **10571982116200633219**. Both paths record
three moves. Its C++ helpers deliberately preserve the source language's existing
**by-value consuming receiver boundary**. Two moves belong to those receiver
boundaries and one to a native value argument. This is not a claim that a raw C++
rvalue cast itself moves an object, nor that arbitrary direct C++ expressions
have that same ownership boundary. Member specialization adds no new runtime
generic dictionary, type erasure or owner representation.

The probe measures complete values and logical resource/move traces. It is not
an operator-new count or elapsed-speed benchmark; native class allocations,
copy/clone work and allocation elision remain ordinary C++ behavior.

## Composition and rejection

Four valid compositions exercise string/array type arguments, nested temporary
owner results, consuming replacement and independent scalar snapshots. Separate
source modules preserve inferred ownership, and the public CLI example returns
`42`. Eight invalid source programs reject readonly mutation, reuse after mutable
or const rvalue consumption, conflicting borrow/consume aliases, possible branch
consumption, wrong class specialization identity and saved native call values.

Four invalid catalogs reject mismatched type specialization, a throwing member,
an unsatisfied native constraint and a deleted member during Kenbi's Clang parse.
The constraint case uses a matching native result type so rejection tests the
constraint independently of result mismatch. Rejected adapters are never
subsequently compiled or executed. Structured KIR tests reject invalid argument
kinds/values, mutually specified fields, oversized lists, injected symbol text
and constructor-template selectors. No exhaustion or intentional crash test runs.

## Executed results

All **seven new source groups / twelve selected source and native-regression
groups** have passing executions. Native object, class-template, owner-result,
receiver-category and consuming-argument regressions are included. The initial
batch stopped the handwritten reference at the static gate because its borrowed
native owner parameter lacked an explicit contract. After adding the matching
`@borrows(other)` annotation to the native template, the reference passes in a
focused rerun. No checker source change, disabled axis or unsafe vouch is used.
A focused signature rerun additionally isolates native constraint rejection.

Complete value/lifetime comparisons pass in **Clang O0, Clang O2, GCC,
ASan/UBSan and full Valgrind**. Ordinary comparison modes also enable UBSan.
ASan uses non-PIE, DWARF4, `detect_leaks=0` and fatal diagnostics. Valgrind checks
all leak kinds with error exit 99. LSan's runtime control reports ptrace
incompatibility; skipped variants provide no leak-free evidence.

All **23 selected KIR native groups**, additional existing foreign-template
regressions, **53 cppbindings groups**, sourcecompiler, sourcecli and Hakuryu CLI
package tests pass. Coverage-report tests and selected six-package `go vet` pass.
Catalog template lists remain independently copied on resolve; the new catalog
regression mutates one resolved list without changing a later resolution.
These focused results do not establish a full repository regression pass.

## Static scope and memory evidence

A fresh unmodified sibling-source Kenbi release build precedes native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. All **208 implementation translation units / 652 reported
function-name entries** pass file-wide ownership, bounds and initialization
checking without findings, unchecked names or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts of
all functions or memory accesses. Locks/tagged unions are off in this profile;
those properties are not claimed as verified.

The directly checked native fixture reports **18 modeled memory functions / 18
verified / 21 reported function-name entries**, all three mandatory axes
file-wide and no findings or unsafe vouches. Its reviewed borrowed parameter
contract describes a synchronous scalar copy that retains no owner reference.
Imported effect/non-retention promises remain explicit; template selection and
header declarations do not invent an implementation safety proof.

The C++ frontend and its runtime code are unchanged in this increment. Its
ordinary binary is rebuilt and checked before snapshot reuse. Runtime sanitizer
evidence here concerns generated native programs, not a new instrumented frontend
build.

The public CLI example returns `42` under Clang O2 and ASan/UBSan. Its generated
source reports **six modeled memory functions / six verified / 38 reported
function-name entries**, with all three mandatory axes file-wide, no findings
and no unsafe vouches. An unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O. The small optimized
example can elide payload allocation; these totals are distinct from the main
workload's logical resource counters.

## Provenance

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL with SHA-256. Frontend inventories include `.cpp`
and `.hpp`; production Go inventories exclude tests. Checker names include
`src/` and its package manifest; dependency names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `3e6f7010501f9e16a2a43168147a0fb0ab5098cb9d10376a12235648818489b8` |
| KIR production Go | 302 | `ff3789cdd13a82f4378fa6cba06cd3bc82d19058f9bf7f8733b698e3db618966` |
| C++ binding production Go | 19 | `6775f725ccbdc6afe9331a3ce16e762cfa48a30f50907b424ad71dd4fdc30ca4` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Native test Go sources (inventory, not execution count) | 1535 | `23d09840322dc71d6b95328e0fed9c9d95bbfe62371398a3fa94e8dd9a053f57` |
| Member-template unit tests and native/public fixtures | 6 | `924e4d3035289dfdb2b103de064c0dac515ef5d4f6dbd823479524d9a449868e` |
| Unmodified Kenbi snapshot | 22 | `9e24ce2fd83ab16d9212a763a1beef7d2526154a3bf34fca7ca784cc1198acd5` |

Kenbi binary SHA-256: `347c21ec4b7b3bf7ff3b6442806900ab5a0bf99ea00fc2db217766452a448b92`.
Release build: Nim 2.2.10, `-d:release`. The checker source snapshot was captured
from the sibling checkout at verification start; the inventory identifies it
independently of subsequent checkout changes.

Ordinary frontend profile: C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Frontend binary SHA-256: `a810037c1abbf2695bda725949f7c6a258d10d384c857118900f9434d90a0097`;
compiler binary SHA-256: `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.
These runs do not establish other platform/ABI profiles.


## Progress and reproduction

Source plan: **2 closed / 46 partial / 0 pending of 48**. Selected low-level
correspondence: **6 closed / 22 partial / 9 pending of 37**, with **28/37 usable
scopes (75.7%)**. Managed API inventory: **0 closed / 18 partial / 0 pending of
18**. Native function/class/template/ownership scopes expand without completing
automatic member-template discovery, source class templates, general references,
constructor-template selection or public owner ABI. These are work-list counts,
not overall language completion or C++ grammar coverage.

Prepare a fresh release checker and isolated temporary/cache directories, then:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeMemberTemplate'
go test ./kir -run '^TestNativeMemberTemplate'
go test ./internal/cppbindings
```

Set `KIR_KENBI` to the fresh checker. The native harness runs its positive controls
and implementation gate before native compilation.

Task-local temporary files, checker snapshots/binaries, frontend snapshots and
caches were removed after verification processes completed. Unique allocated
storage removed: **357,830,656 bytes**, counted once per filesystem device/inode
using allocated blocks × 512, including directory blocks.
