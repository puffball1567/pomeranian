# Native C++ free operator verification

Run date: 2026-11-19 (JST). See the [feature contract](../cpp-native-free-operators.md),
[source example](../../examples/native-free-operators/main.kirsrc),
[native header](../../examples/native-free-operators/number.hpp) and
[discovery plan](../../examples/native-free-operators/selections.json).

## Accepted semantics and independent comparisons

Reviewed imports select addressable namespace/global C++ free operators using
exact function-pointer signatures. The workload covers class/class and
scalar-left/right addition, unary negation/logical-not, custom equality, global
comparison, mutable compound assignment, consuming value/rvalue operands and
owner-valued results. Source helpers infer borrow, mutable borrow and consume
obligations. Checked KIR survives canonical encode/decode without new operator
nodes or changes to native type identity.

The handwritten Go model compares **512 input pairs × seventeen complete
payload/lifetime/move/event values = 8,704 values per working mode**. Equality
deliberately compares low bytes. Eight logical resources are created and
released per evaluation, ending with zero live resources. Two native value
parameters move once each; relaying an rvalue into a result moves once, for
**three native moves**. The existing argument adapter adds no wrapper move.
An imported logical-or function receives an eagerly evaluated RHS: one event
executes even when its native left value is true. This does not change source
logical short-circuit semantics.

A separate **1,024-evaluation / 17,408-complete-value** handwritten C++ reference
uses native operator expressions and the same declared parameter categories.
Every payload, lifetime, move and event value agrees, followed by independent
Go checksum **6114034055604079576**. Full arrays compare before checksum acceptance.
Unsigned arithmetic is defined. Logical resource/move counters are not counts of
all process allocations or an elapsed-speed benchmark.

## Standard library, modules and composition

Direct `<bitset>` imports bind real `std::operator&`, `std::operator|` and
`std::operator^` on **std::bitset<64>**, without a custom header, alias or
forwarding function. An exact destination function pointer deduces native
specializations; an explicit structured `64` constant target also executes.
**512 pairs × four complete 64-bit results = 2,048 values per mode** match Go.
The C++ observation harness reads complete results through native `to_ullong()`
on a 64-bit bitset; no new source exception bridge/accessor binding is claimed.

Five compositions return `42`: nested temporary operands/results, scalar-left
replacement after borrowing the old owner, nested value/rvalue transfers,
automatically inferred helper consumption after mutation and repeated shared
const borrowing of one owner. The public CLI example also returns `42`.

A separate source module feeds public C++ and C ABI scalar wrappers. A separately
compiled C++ client includes both public headers and links the generated library
object. **512 inputs × six complete values = 3,072 values per mode** compare
both sums and resource/move deltas. Each pair of API calls creates/releases six
logical resources with zero native moves; private native-owner storage does not
escape either public header. This is a C++ client calling both linkage forms,
not a new standalone C-language client test.

Six invalid source programs reject readonly mutation, reuse after consumption,
double consumption, conflicting mutable/consume aliases, saved native call
values and branch-dependent consumption. Six invalid discovery selections reject
ambiguous, throwing, deleted, missing/member-only and injected declarations.
Four invalid explicit catalogs reject throwing/deleted targets, wrong arity and
wrong result type during Kenbi's Clang parse. Rejected adapters are never
subsequently compiled or executed. No exhaustion or intentional crash test runs.

KIR unit checking covers **33 canonical free names × two qualification forms ×
five native argument modes × two result profiles = 660 declaration/transport
combinations**. These are lexical/type/ownership checks, not claims that every
combination is a legal native signature. Native admissibility is established by
C++ signature checks and executed workloads. Guards reject member-only names,
invalid qualifiers, injected/inline template text, ordinary foreign-call symbol
widening and operator factories without native operands. Catalog resolution
copies target names and passing modes independently.

## Executed results

All **eight new source groups / fourteen selected frontend groups** pass in one
batch. Existing native member operators, standard bitset member operations,
member-operator references, borrowed/consuming native arguments and native owner
results are included as regressions.

The main matrix, reference, standard-library probe, five compositions and public
CLI example pass in **Clang O0, Clang O2, GCC, ASan/UBSan and full Valgrind**.
The separate library/client probe passes Clang O0/O2, ASan/UBSan and full Valgrind.
Ordinary comparison modes also enable UBSan. ASan uses non-PIE, DWARF4,
`detect_leaks=0` and fatal diagnostics. Valgrind checks all leak kinds with error
exit 99. LSan's runtime control reports ptrace incompatibility; skipped variants
provide no leak-free evidence.

All **25 selected KIR groups**, **58 cppbindings groups**, sourcecompiler,
sourcecli, binding CLI and Hakuryu CLI package tests pass. Coverage-report tests
and selected seven-package `go vet` pass. These focused executions do not
establish a full repository regression pass.

## Static scope and runtime memory

A fresh unmodified sibling-source Kenbi release build precedes native compilation.
Static-only double-free, unchecked-index and uninitialized-read controls detect
their defects. All **209 implementation translation units / 657 reported
function-name entries** pass file-wide ownership, bounds and initialization
checking without findings, unchecked names or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts
of all functions or memory accesses. Locks/tagged unions are off in this profile;
those properties are not claimed as verified.

The directly checked native fixture reports **18 modeled memory functions / 18
verified / 22 reported function-name entries**, all three mandatory axes
file-wide with no findings or unsafe vouches. Borrow/transfer annotations describe
actual synchronous non-retaining operations. Declaration matching does not
invent an implementation safety proof or effect/retention contract.

The C++ frontend is unchanged in this increment. It is rebuilt after the static
gate and its complete ordinary source/compiler/flags/binary fingerprints are
checked before reuse. Runtime sanitizer evidence concerns generated applications,
not a new instrumented frontend build.

The public example independently passes all three mandatory file-wide axes for
**36 reported function-name entries**, with **six modeled memory functions / six
verified**, no findings and no unsafe vouches. Clang O2 and ASan/UBSan return `42`.
An unsuppressed full Valgrind run reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are complete process totals including runtime/I/O. Optimized example
payload allocations may be elided; process totals differ from the main
workload's logical counters. These runs do not establish freestanding support,
heap/stack/WCET budgets or every platform/ABI profile.

## Provenance

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL with SHA-256. Frontend inventories include `.cpp`
and `.hpp`; production Go inventories exclude tests. Checker names include
`src/` and its package manifest; dependency names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 381 | `6d1228e29e73f5923e38c9d640cab75933af2be7dd129865348f87e8dd6e7de5` |
| KIR production Go | 304 | `cfcea146d8c81f4710b7ec0407e5a46d6710329248c9c0982fd77448c2482a30` |
| C++ binding production Go | 20 | `1866018126d5f2da1b92a8b9385d260a0c9fe82c15cf5db2cd50e956bf88dc56` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Native frontend test Go sources (inventory, not execution count) | 1552 | `9d2d3c60929cdc6d2a020d4c3b9b46d93f4cf1f720f06cb5a407f4fb9b2b70c4` |
| Free-operator source tests and public fixtures | 9 | `7e7ad8ffbd4a910050c4a350714f6fd4c15b432eaade1e258db46e83573fa754` |
| Unmodified Kenbi snapshot | 22 | `2719bcb20863a0dd7f92213f81bc2487d91747ce665b96d9576149bff9abbd0a` |

Kenbi binary SHA-256: `c1c8035a2af683960f2885244a7f6a69894f64476473ef0ae9538bfb9fc43396`.
Release build: Nim 2.2.10, `-d:release`. No checker source patch is used.
The snapshot identifies the source independently of later checkout changes.

Ordinary frontend profile: C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Frontend binary SHA-256: `44ddf63ed8d1366fed7d2ed89ef15db6db897423988d4be64c025484c631058f`;
compiler binary SHA-256: `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.

## Progress and reproduction

Source plan: **2 closed / 46 partial / 0 pending of 48**. Selected low-level
correspondence: **6 closed / 23 partial / 8 pending of 37**, still **29/37 usable
scopes (78.4%)**. Managed API inventory: **0 closed / 18 partial / 0 pending of
18**. This expands existing native operator/class/discovery/template scopes;
it does not close a new row. Catalog version 3, acceptance goals, fingerprint
and denominator are retained. These are work-list counts, not overall language
completion or exhaustive C++ grammar coverage.

Prepare a fresh release checker and isolated temporary/cache directories, set
`KIR_KENBI` to that checker, then run:

```sh
go test -count=1 -v -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeFreeOperator.*|NativeOperators|NativeOperatorStandardLibrary|NativeOperatorReference|NativeConsumingArguments|NativeObjectArguments|NativeOwnerResults)$'
go test ./kir -run '^TestNative(FreeOperator|Operator|Object|Receiver|OwnerResult|Consuming|Argument|MemberTemplate)'
go test ./internal/cppbindings ./tools/coverage-report
```

The native harness runs positive controls and the complete implementation gate
before native compilation. Source infix/ADL lookup, hidden friends without
addressable namespace declarations, enum-only operators, reference results and
general conversions remain separate capabilities.

Task-local checker/frontend snapshots, native binaries, verification inputs and
caches were removed after all verification processes completed. Unique allocated
storage removed: **319,078,400 bytes**, counted once per filesystem device/inode
using allocated blocks × 512, including directory blocks.
