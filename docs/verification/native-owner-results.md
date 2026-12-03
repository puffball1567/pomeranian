# Native C++ owner-valued result verification

Run date: 2026-11-18 (JST). See the [binding contract](../cpp-native-owner-results.md)
and [public example](../../examples/native-owner-results/main.kirsrc).

## Workloads and acceptance

C++ free/static factories and const/mutable/rvalue instance methods return exact
native class values into automatic inline owners. Explicit free-function template
arguments select concrete factories; native class specializations retain separate
result identities. The source pipeline supports independent clones, cross-class
results, inferred consuming forwarding, temporaries and replacement.

The typed workload checks **1,550 input observations × eleven payload types ×
eleven complete values = 187,550 values per working mode**. Payloads are bool,
eight fixed-width integers, float32 and float64. Eight payload observations and
three native live/create/release counters match an independent handwritten Go
value model. Floats compare full bits, including signed zero and NaN payloads.
Each evaluation leaves zero live logical resources, seven created and seven
released. Observations are not necessarily distinct inputs.

Five executable compositions exercise nested temporary factories/clones,
consuming cross-class results, replacement from a borrowed clone of the same
variable, independence after replacing the original and nested consuming-result
replacement. A discovered free/static
factory and clone compose through separate source modules. The public CLI example
consumes a native builder into a different packet class and returns `42`.

Eight invalid source programs reject reuse after direct/forwarded consumption,
readonly mutation, use after owner assignment, reuse after thawing, unsupported
aggregate owner storage and saved native owner-returning function references.
Three invalid native catalogs reject wrong factory specializations, wrong result
class identity and substitution of a borrowed reference for a class value through
Kenbi's Clang parse. Invalid adapters are never subsequently compiled or executed.

Discovery tests cover class-local and cross-namespace aliases, a class recovered
by a bounded declaration query, free/static factories and instance value results.
CV-qualified/reference/pointer results, throwing functions, native owner
arguments and missing non-retention promises reject without partial catalogs.

## Result elision and memory checks

A separate **1,024-evaluation / 7,168-complete-value** workload compares generated
factory/clone calls with handwritten C++ calls and a handwritten Go checksum.
Both paths must perform **zero operator-new calls and zero native moves** while
creating/releasing four logical resources per evaluation. A stack callable
initializes the owner's native member directly from the result prvalue, preserving
C++17 result elision without an erased callable or heap box. Consumed receiver
parameters and native xvalue results can still perform class-defined moves;
the zero-move claim is limited to this factory/clone workload.

The typed matrix and result-elision probe pass Clang O0, Clang O2, GCC,
ASan/UBSan and full Valgrind. Ordinary comparison modes also use UBSan.
The elision probe's handwritten Go checksum is **297017370053256067**.
LSan's runtime positive control reports ptrace incompatibility; its skipped
matrix variant supplies no leak evidence. Working leak verification uses full
Valgrind, every leak kind and error exit 99. ASan uses non-PIE, DWARF4, fatal
findings and `detect_leaks=0`. There are no exhaustion or intentional runtime
crash workloads.

The public generated example returns `42` in Clang O2 and ASan/UBSan. An
unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O allocations. The
example's generated Kenbi report has **39 function-name entries / six modeled
memory functions / six verified**, with the three mandatory axes file-wide and
no findings or unsafe vouches. This denominator belongs to the example, not the
compiler implementation.

## Kenbi and source provenance

A fresh, unmodified sibling-source Kenbi release build gates native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls must
detect their defects. All **208 implementation translation units / 652 reported
function-name entries** pass file-wide ownership, bounds and initialization
checking, without unchecked names, findings or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts of
all implementation functions or memory accesses. Lock/tagged-union axes are off
in this profile; those properties are not claimed as verified.

Digest convention: sort relative UTF-8 filenames, then SHA-256 each filename,
NUL, complete file bytes and NUL. The frontend includes `.cpp`/`.hpp`; Go
inventories exclude tests. Checker names use `src/` and its package manifest;
checksums names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `9e521c6d95b6265fb0b1d6b80a5eb22a3b801b8474f5d00b52f86c2a0af2028f` |
| KIR production Go | 295 | `307ab30678167b9d79ed6f1578bd52183bee38645ef00d8c500bdd90690c4b6e` |
| C++ binding production Go | 16 | `f8071c64d57d24183959f37e7e03adf08b15cbd921d3569c67ecdb8c047b9ef1` |
| Unmodified Kenbi snapshot | 22 | `28facde9f817314d7867e34fc317b69bd01aadeac3353b13f8c647d78ef552f1` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi binary SHA-256: `369936fed2ae3dabc337862898db2df4129023b0eb22f8756be4c1eae66aa9f7`.
It was built with Nim 2.2.10 and `-d:release`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.
These runs do not establish other platform/ABI profiles.

The final focused native batch passes **all seven new source groups**. Across
the focused batches, **twelve distinct source/native-regression groups** pass,
including existing constructor, copyable-class, native-owner and receiver-qualifier
regressions. All **47 selected KIR groups** pass, including native result/receiver
contracts and existing scalar self-move rejection. Full package checks pass for
cppbindings, sourcecompiler, sourcecli, the Hakuryu CLI and coverage-report;
selected six-package `go vet` also passes. These are focused results, not a claim
that every repository test ran.

The initial composition batch exposed an overly broad owner-replacement guard.
Checked native-owner calls return distinct by-value result slots, so replacement
from a borrowed clone or a consuming result is now admitted while ordinary
argument alias/liveness checks remain active. Direct self-moves remain invalid.
The final seven-group batch passes after this correction; the initial wider
batch is not recorded as one clean monolithic run.

The C++ frontend implementation is unchanged in this increment. The ordinary
snapshot uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4` and validates source,
compiler, flags and binary hashes before reuse. Its binary SHA-256 is
`4e2d9e5c94916e597b72c33ede06e103f44a12619bbcca57c3390511a9ecb1d0`;
compiler binary SHA-256 is
`31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Sanitizer evidence here concerns generated programs, not a new instrumented
frontend build.

## Progress accounting

The source plan remains **2 closed / 46 partial / 0 pending of 48**. The selected
low-level correspondence remains **6 closed / 22 partial / 9 pending of 37**,
with **28/37 usable scopes (75.7%)**. Managed API rows remain **0 closed /
18 partial / 0 pending of 18**. This expands native function/class/result scopes;
it does not complete general references, raw pointers, native owner arguments,
class-template discovery or public native owner ABI. Work-list counts are neither
C++ grammar coverage nor overall language completion.

After preparing a fresh checker and isolated temporary/cache directories:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeOwnerResult'
```

Set `KIR_KENBI` to the freshly built checker. The harness runs its static gate
before native builds. Binding package checks use `go test ./internal/cppbindings`.

Task-local temporary files and caches were removed after verification.
Unique allocated storage removed: **416,378,880 bytes**, counted once per
filesystem device/inode using allocated blocks × 512.
