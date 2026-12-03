# Public nested class and class-alias verification

Run date: 2026-11-19 (JST). See the [feature contract](../cpp-native-nested-classes.md),
[selection plan](../../examples/native-nested-classes/selections.json) and
[source example](../../examples/native-nested-classes/main.kirsrc).

## Accepted behavior and independent models

Public ordinary nested classes/structs and public using/typedef class aliases
work through header discovery, existing named source imports and checked KIR.
Constructors, methods, static factories, consuming static functions, nested
classes and nested scoped enums retain canonical native identities. Alias
qualifiers preserve lexical scope and explicit global qualification.

For the same selections, alias-qualified and canonical plans produce
**byte-identical catalogs**, including ownership and native callable contracts.
The discovery change adds no alias-specific runtime wrapper, ownership
conversion or type box. Existing automatic destruction, read/mutable borrowing,
consumption and independent clone behavior remain in force.

The main workload compares **1,550 observations × fourteen complete Go-modeled
payload/identity/lifetime values = 21,700 values per working mode**. Nine full
uint64 payloads, two native identity results and three resource counters match
an independent handwritten Go model. Inputs include unsigned boundary words and
wrapping arithmetic; observations are not necessarily distinct inputs. Another
**1,550 native move-trace assertions per mode** are checked separately.

Each evaluation creates and releases three logical payload resources through
move-only unique_ptr-backed native owners and ends with zero live resources.
The source helper infers consumption, and source-only constness still allows
ownership transfer. A handwritten C++ reference performs the same operations,
including that helper's by-value ownership boundary.

A separate **1,024-evaluation / 14,336-Go-value** probe compares generated calls
with the complete handwritten C++ result and a handwritten Go checksum. Both
native paths must have **two native moves per evaluation**. This is a move and
logical-lifetime probe, not an operator-new count or elapsed-speed benchmark;
native allocation elision and class-defined costs remain ordinary C++ behavior.

## Access, ambiguity and rejection boundaries

Four discovery groups cover nested classes, lexical/global alias chains,
canonical identity, overload selection and access. Eight class/member selection
cases reject nonpublic classes, protected ancestors, private aliases and public
aliases exposing private native identities. One additional enum case rejects a
private alias qualifier. Cross-namespace alias-only selections force additional
queries and verify that their real enclosing class access is retained.

An alias-constructor name that also names a native static member rejects without
an explicit signature; constructor and static function signatures disambiguate
successfully. A private scalar alias inside a public native signature still
resolves to its ordinary value representation.

Six invalid source programs reject const mutation, use after transfer, conflicting
aliases, use after possible branch consumption, wrong native owner identity and
saved native call values. Valid source wrappers compose through separate source
modules. The public CLI example returns `42`. Rejected source does not compile
or execute as a native program. No intentional crash/exhaustion test is used.

## Executed results

All **five new source groups / ten selected native and discovery-regression
groups** have passing executions. The initial batch rejected two comparison
harnesses during the Kenbi parse because they omitted `iostream`; no native
program from either harness was compiled or run at that point. After adding
the header, the two corrected groups pass in one focused batch using the same
checked ordinary frontend snapshot.

The payload/identity/lifetime matrix passes in **Clang O0, Clang O2, GCC,
ASan/UBSan and full Valgrind**. The direct C++ reference probe passes in all five
modes, with Go checksum **1566478038718729091**. CLI use, source modules and six
source rejection cases also pass. LSan's positive control reports ptrace
incompatibility; skipped variants supply no leak-free evidence.

The cppbindings full package run and final four-group discovery extension run
have **52 distinct passing test groups** in total. Binding CLI, sourcecompiler,
sourcecli and Hakuryu CLI package tests pass; the bindings tool has no separate
test package cases and is exercised through its binding CLI. Coverage-report
tests and selected eight-package `go vet` pass. Progress metadata keeps catalog
tool implementation locations separate from source-frontend implementation
credit. These are focused results, not a full repository regression claim.

## Memory evidence and checker scope

A fresh unmodified sibling-source Kenbi release build precedes native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. The complete **208 translation units / 652 reported function-name
entries** pass file-wide ownership, bounds and initialization checking, with no
findings, unchecked names or unsafe vouches.

Implementation `memoryFunctions=0` and `verified=0` are modeled-operation
counters. The directly checked nested fixture also reports **0 / 0**, with
**16 reported function-name entries** and all three axes file-wide. These are
recorded tool counters, not claims that every ownership operation or native
member body has a complete proof. Locks/tagged unions are off in this profile;
those properties are not claimed as verified. Reviewed safety/effect/non-retention
promises remain explicit. Discovery does not invent implementation safety.

Generated programs run under Clang O0/O2, GCC, ASan/UBSan and full Valgrind.
Ordinary comparison modes also enable UBSan. ASan uses non-PIE, DWARF4,
`detect_leaks=0` and fatal diagnostics. Full Valgrind checks all leak kinds and
uses error exit 99. LSan's runtime control is reported separately; an unavailable
or ptrace-incompatible variant provides no leak-free evidence.

This increment changes Go declaration discovery, not the C++ frontend or KIR
runtime. The ordinary frontend is rebuilt and its source/compiler/flag/binary
inventory checked before snapshot reuse. Runtime sanitizer evidence here is for
generated native programs; this is not a new instrumented frontend-build claim.

The public example returns `42` under Clang O2 and ASan/UBSan. Its generated
source reports **six modeled memory functions / six verified / 41 function-name
entries**, with all three mandatory axes file-wide, no findings and no unsafe
vouches. An unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O. The simple optimized
example can elide native allocations; its process totals are distinct from the
logical resource/move counters in the main workload.

## Provenance

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL with SHA-256. Frontend inventories include `.cpp`
and `.hpp`; production Go inventories exclude tests. Checker names include
`src/` and its package manifest; dependency names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `3e6f7010501f9e16a2a43168147a0fb0ab5098cb9d10376a12235648818489b8` |
| KIR production Go | 301 | `9eac40b0544ef82e2b868166ced8972f5cdf100d45d1dffb0b24d71e5cbc7379` |
| C++ binding production Go | 19 | `6775f725ccbdc6afe9331a3ce16e762cfa48a30f50907b424ad71dd4fdc30ca4` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Unmodified Kenbi snapshot | 22 | `3516af97c89d2ed302f9ee47bf6ea31c9cf6986bedb5dda0f8dd2c8164d258aa` |

Kenbi binary SHA-256: `1e328e9094b681646bca9a036876d5cbfbd556523bf230e64d6d6eed3c6fe2f4`.
Release build: Nim 2.2.10, `-d:release`. The checker snapshot was captured from
the sibling source at verification start; the source inventory identifies it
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
18**. This expands native function/class/discovery scopes; it does not close
source inheritance, general references/pointers, arbitrary class-template
header discovery or public owner ABI. These are work-list counts, not overall
language completion or C++ grammar coverage.

Prepare a fresh release checker and isolated temporary/cache directories, then:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeNestedClasses'
go test ./internal/cppbindings
```

Set `KIR_KENBI` to the fresh checker. The native harness runs its positive controls
and implementation gate before native compilation. The public bindings CLI uses
`hakuryu-bindings -plan` with the example's selection plan and include directory.

Task-local temporary files, checker source/binaries, frontend snapshots and
caches were removed after verification processes completed. Unique allocated
storage removed: **381,071,360 bytes**, counted once per filesystem device/inode
using allocated blocks × 512, including directory blocks.
