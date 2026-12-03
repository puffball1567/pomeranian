# Native consuming class argument verification

Run date: 2026-11-19 (JST). See the [argument contract](../cpp-native-consuming-arguments.md),
[compiler architecture](../compiler-architecture.md) and
[public example](../../examples/native-consuming-arguments/main.kirsrc).

## Native semantics and independent comparisons

Native class arguments now accept exact by-value `T`, rvalue-reference `T&&`
and const-rvalue-reference `const T&&` types. All three consume source bindings.
Free/static functions, constructors, factories and instance methods use one
shared ownership policy. Source helpers infer consumption; source code does not
supply manual release operations or lifetime parameters.

The main workload compares **1,550 observations × eleven payload types × thirteen
complete payload/lifetime values = 221,650 Go-modeled values per working mode**.
Payloads are bool, eight fixed-width integers, float32 and float64. The independent
handwritten Go model checks ten payload results and live/create/release counters.
Floats compare complete bits, including signed zero and NaN payloads. Observations
are not necessarily distinct inputs. Another **17,050 native move-trace assertions
per mode** check the C++ transport separately from the Go model.

The fixture owns real heap payloads through `std::unique_ptr`; copying is deleted.
Every evaluation creates and releases twelve payload resources and leaves zero
live resources. The C++ adapter forwards the caller's wrapper storage through an
rvalue reference, avoiding an extra wrapper move. Native value parameters still
perform their own moves, while rvalue references bind directly. Forming a native
rvalue reference does not itself move or destroy its referent: source consumption
restricts subsequent source use, and normal C++ lifetime rules still apply.

A separate **1,024-evaluation / 13,312-value** workload compares generated calls
with handwritten C++ and a handwritten Go checksum. Both paths must perform
**twelve payload allocations per evaluation** in Clang O0/O2, GCC and ASan/UBSan,
with `-fno-builtin` keeping this allocation-count probe observable. The native
move assertion is **ten per evaluation** in all five working modes. The adapter
adds **zero heap allocations and zero extra native moves** relative to that
reference in the measured profiles. These measurements describe this probe, not arbitrary imported class
bodies, elapsed runtime speed or a no-allocation language guarantee.

Valgrind replaces `operator new`, bypassing the application allocation counter.
A native allocation control counts one call with `-fno-builtin` ordinarily and
zero under Valgrind despite the same returned value. The default optimized
control can also elide that allocation. Consequently the Valgrind cost variant
checks complete values, native moves and every runtime memory/leak diagnostic,
while explicitly omitting only the unusable application allocation-count
assertion. Its static ownership/bounds/initialization checks remain mandatory.
The other four modes retain the exact twelve-allocation assertion.

Ten invalid source programs reject reuse after consumption, repeated/conflicting
arguments, bad branch joins and readonly receiver mutation. Three invalid native
catalogs reject mismatched value/rvalue/const-rvalue signatures during Kenbi's
Clang parse, before native compilation or execution. Six valid compositions
exercise temporary arguments, inferred forwarding, returned owners, replacement
and branch exits. Header discovery and the CLI also execute the public example.
No intentional crash, overflow or exhaustion workload is used.

## Compiler bounds and runtime memory checks

The fresh checker initially stopped compilation on nine existing bounds-proof
findings. Four production files now express the bounds directly: hexadecimal
conversion masks nibble indices, its digit storage has a known array extent, and
CLI lookahead compares against a guarded upper bound without adding to the
argument index. The original byte ranges and CLI loop already constrained those
values; this change makes the bounds explicit to the current checker.

The generated fixed-array runtime also retains its existing explicit index
checks and uses `std::array::at` for the final access. This supplies a checked
container operation when a dependent template bound cannot be established by
the current static analysis, without an unsafe suppression or removed check.

The instrumented frontend workload covers thirteen compiler graphs, including
native argument modes, all 256 byte values through three string/byte conversion
paths, and rejected source. ASan/UBSan and full Valgrind must reproduce ordinary
compiler transport and diagnostics byte for byte. Seven CLI argument variants
per tool cover valid configuration and missing option values. These checks test
the compiler process in addition to generated native programs.

ASan uses non-PIE, DWARF4, fatal findings and `detect_leaks=0`. Full Valgrind checks
all leak kinds with error exit 99. LSan is reported separately: an unavailable or
ptrace-incompatible runtime control supplies no leak evidence. Reviewed native
contracts remain explicit; header extraction does not invent safety proofs.

## Executed results

All **eight new source groups / 21 selected source and native-regression
groups** have passing executions across the focused batches. Initial batches
stopped affected generated programs at the static gate; corrected groups were
rerun. The final five-group matrix and separate cost batch both pass with the
final checker snapshot. The unchanged 13-graph compiler-memory group passed with
the initial snapshot; the final fixed-array regression additionally checks **24
compiler inputs** under instrumented builds.

The main consuming matrix matches all complete values in **Clang O0, Clang O2,
GCC, ASan/UBSan and full Valgrind**. Ordinary comparison modes also use UBSan.
The cost probe matches handwritten Go checksum **17114397449938654083** and the
mode-specific allocation/move assertions described above. Six compositions,
header-discovered source modules, CLI use, ten source rejection cases and three
native signature guards pass. LSan controls report ptrace incompatibility;
skipped variants provide no leak-free evidence.

The fixed-array regression compares **512 input pairs × twelve element types ×
eight index widths**, including negative/maximum/wrapping indices, zero extents,
defaults and independent snapshots. Its matrix, side effects, freestanding,
rejection and compiler-memory subgroups all pass.

All **55 selected KIR groups** pass. Cppbindings, sourcecompiler, sourcecli and
Hakuryu CLI package tests, coverage-report tests and the selected six-package
`go vet` pass. The generated progress reports retain their denominators and
reference the new executed source groups.

The public CLI example returns `42` under Clang O2 and ASan/UBSan. An
unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals, including runtime/I/O. The simple optimized
example can elide native payload allocations; it is distinct from the explicit
allocation-count probe above. Its generated source passes the final checker
with **38 function-name entries / six modeled memory functions / six verified**,
all three mandatory axes file-wide, no findings and no unsafe vouches.

## Regression boundaries

The generated fixed-array helper and the shared hexadecimal test writer changed
while completing these checks. The final runs therefore include native owner
results, receiver qualifiers, lvalue arguments and fixed-array boundary behavior
alongside the new consuming arguments. Initial static rejections remain distinct
from subsequently passing executions; they are not counted as passing runs.

The selected six-package `go vet` covers KIR, cppbindings, sourcecompiler,
sourcecli, Hakuryu CLI and coverage-report. A broader invocation including the
whole cppfrontendtest package reports an existing self-assignment fixture in
`destructuring_test.go` and two oversized-shift fixtures in
`constant_expressions_test.go`; that broader vet invocation did not pass.
These focused checks do not establish a full repository regression pass.

## Kenbi and provenance

A fresh, unmodified sibling-source Kenbi release build gates native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. All **208 implementation translation units / 652 reported
function-name entries** pass file-wide ownership, bounds and initialization
checking without findings, unchecked names or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts
of all functions or memory accesses. Lock/tagged-union checking are off in this
profile; those properties are not claimed as verified.

The consuming heap-owner fixture reports **17 modeled memory functions / 17
verified** and the discovery fixture **9 / 9**, without findings or unsafe
vouches and with all three required axes file-wide. A properly annotated dependent
`std::move` return produced an incidental [checker diagnostic](kenbi-dependent-std-move.md).
The fixture uses the equivalent C++20 implicit-move return; no checks were disabled.

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL using SHA-256. Frontend inventories include `.cpp`
and `.hpp`; Go inventories exclude tests. Checker names use `src/` and its
package manifest; checksums names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 379 | `3e6f7010501f9e16a2a43168147a0fb0ab5098cb9d10376a12235648818489b8` |
| KIR production Go | 301 | `9eac40b0544ef82e2b868166ced8972f5cdf100d45d1dffb0b24d71e5cbc7379` |
| C++ binding production Go | 18 | `98a7a69b774d188397b42ad3861fbaa81eee38f0a3c2bd7ef70338a6a99e2b0b` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Kenbi snapshot at initial verification | 22 | `fd642945e90065bc62d3704a5c3872b8a3b8ae7646d192e1d821947d7dfaeade` |
| Kenbi snapshot at final acceptance | 22 | `3516af97c89d2ed302f9ee47bf6ea31c9cf6986bedb5dda0f8dd2c8164d258aa` |

The checker checkout changed during this verification. Both snapshots were
unmodified copies of its source at capture time; the final acceptance batch
uses the later snapshot. Analysis is reproducible from these inventories rather
than an unspecified installed executable.

Initial Kenbi binary SHA-256: `2fd72a2c6cadf95cf12f7f870408bcf2d28a70dc6f9017c82e01b9eb2e21f774`.

Final Kenbi binary SHA-256: `b58241af9c9de193283e70eb6801146468058a990b87db532c1f238446f884e7`.
Both are release builds using Nim 2.2.10. Toolchain: Clang 14.0.0, GCC
11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1. These runs do not establish
other platform/ABI profiles.

The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is `a810037c1abbf2695bda725949f7c6a258d10d384c857118900f9434d90a0097`;
compiler binary SHA-256 is `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Source/compiler/flag/binary hashes are checked before snapshot reuse. The
instrumented frontend is built separately; an ordinary snapshot is never used
as evidence of an instrumented compiler run.


## Progress accounting and reproduction

The source plan remains **2 closed / 46 partial / 0 pending of 48**. Selected
low-level correspondence remains **6 closed / 22 partial / 9 pending of 37**,
with **28/37 usable scopes (75.7%)**. Managed API rows remain **0 closed /
18 partial / 0 pending of 18**. Native function/class/ownership scopes expand
without completing general source references, class-template discovery, raw
pointers or public native-owner ABI. These work-list counts are neither C++
grammar coverage nor language completion.

After preparing a fresh checker and isolated temporary/cache directories:

```sh
go test -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeConsuming'
```

Set `KIR_KENBI` to the fresh checker. The harness runs its static gate before
native builds. Binding package checks use `go test ./internal/cppbindings`.

Task-local temporary files, checker snapshots, compiler binaries and caches were
removed after all verification processes completed. Unique allocated storage
removed: **751,108,096 bytes**, counted once per filesystem device/inode
using allocated blocks × 512, including directory blocks.
