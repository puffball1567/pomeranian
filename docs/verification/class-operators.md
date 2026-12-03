# Source value-class operator verification

Run date: 2026-11-19 (JST). See the [feature contract](../cpp-class-operators.md)
and [public CLI example](../../examples/class-operators/main.kirsrc).

## Value semantics and independent comparisons

Root value classes declare unary and binary arithmetic, bitwise, shift,
comparison and logical-not operators. Fixed value signatures use readonly
receivers, exact existing value-method overload selection and ordinary typed
KIR calls. The matrix includes unary/binary `+` and `-`, class/scalar overloads,
custom low-byte equality and equality-based inequality. A same-shaped class of
another nominal identity rejects. Checked KIR survives canonical encode/decode
without source class/operator-call nodes escaping into the backend.

The main handwritten Go comparison checks **512 input pairs × 22 complete
values/flags = 11,264 values per working mode**. Unsigned arithmetic is defined;
divisors are made nonzero and shift counts masked. Equality deliberately differs
from structural equality, so the inequality checks exercise the declared
operator rather than accepting an incidental field comparison.

A separate handwritten C++ class declares real C++ operators, leaving `!=` to
C++20 rewriting. Its **1,024 evaluations / 22,528 complete values and flags**
match generated source results and the independent Go checksum
**17330025204569566318**. Full arrays compare before checksum acceptance.
These results cover the stated fixed-value subset, not arbitrary C++ overload
resolution or conversion ranking.

A stateful native fixture checks **1,550 observations × nine complete values and
event counters = 13,950 values per mode**. Binary operands each run once in
left-to-right order; the rewritten inequality also evaluates each operand once.
A unary temporary executes once. The imported scalar event recorder has an
explicit reviewed synchronous effect contract and is checked before compilation.
Observation counts need not represent distinct inputs.

## Compositions, rejection and representation

Six compositions return `42`: nominal class addition/unary declarations, a
scalar-result overload, float32 addition with checked integer conversion, an
operator body with an automatically released `box` local, explicit inequality
precedence and an ordinary named `operator()` method. The public example also
returns `42` with a semicolonless initialized readonly field before its operator.

Seventeen invalid programs reject wrong predicate results, bad arity, defaults,
generics, static/logical/compound declarations, duplicate overloads,
resource-bearing signatures, receiver mutation, wrong nominal operands,
scalar-left calls, class compound assignment and prefix/postfix increment.
Class updates retain their source operation identity until checking, preventing
desugaring from silently accepting them via an unrelated `+` declaration.
Rejections are ordinary status-1 diagnostics, not native crash tests.

Operators lower to private value records and ordinary function calls. No new
operator runtime, dynamic dispatch, heap owner or KIR operator node is added.
The allocating-body composition uses existing automatic cleanup. This does not
publish a native C++ operator ABI, discover imported C++ operators, add free or
conversion operators, or enable managed-resource operator signatures.

## Executed checks

All **seven new source groups / twelve selected frontend groups** pass in the
final batch. Existing class lowering/differential, function overload,
integer-operator and value-method rejection groups are included. Integer
compound assignments remain valid while unsupported class updates reject.

The main matrix, native reference, effects, six compositions and CLI example pass
in **Clang O0, Clang O2, GCC, ASan/UBSan and full Valgrind**. Ordinary comparison
modes also enable UBSan. ASan uses non-PIE, DWARF4, `detect_leaks=0` and fatal
diagnostics. Valgrind checks all leak kinds with error exit 99. LSan's runtime
positive control reports ptrace incompatibility; skipped variants provide no
leak-free evidence.

Coverage-report tests, sourcecompiler/sourcecli/Hakuryu CLI package tests and
selected six-package `go vet` pass. These focused results do not establish a
full repository regression pass.

## Static verification and process memory

The modified frontend is built separately with ASan/UBSan after the mandatory
static gate. **Nineteen source module graphs: two valid and seventeen rejected**
pass instrumented compiler execution and full Valgrind. Valid transport and
ordinary status-1 diagnostics match the ordinary compiler byte-for-byte.
This exercises compiler memory behavior as well as generated-program behavior;
the instrumented build uses the final parser/checker changes.

A fresh unmodified sibling-source Kenbi release build precedes native compilation.
The static-only double-free, unchecked-index and uninitialized-read controls
detect their defects. All **209 implementation translation units / 657 reported
function-name entries** pass file-wide ownership, bounds and initialization
checks without findings, unchecked names or unsafe vouches. Implementation
`memoryFunctions=0` and `verified=0` are modeled-operation counters, not counts
of all functions or memory accesses. Locks/tagged unions are off in this profile;
these properties are not claimed as verified.

The public example's generated C++ independently passes all three mandatory
file-wide axes for **24 reported function-name entries**, with zero findings,
modeled memory functions or unsafe vouches. Clang O2 and ASan/UBSan return `42`.
An unsuppressed full Valgrind execution reports:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These are process totals including runtime/I/O, not an allocation benchmark.
They do not establish heap/stack budgets, freestanding support, WCET or other
platform/ABI profiles.

## Provenance

Digest convention: sort relative UTF-8 filenames; hash each filename, NUL,
complete file bytes and NUL with SHA-256. Frontend inventories include `.cpp`
and `.hpp`; production Go inventories exclude tests. Checker names include
`src/` and its package manifest; dependency names are relative to its source root.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 381 | `6d1228e29e73f5923e38c9d640cab75933af2be7dd129865348f87e8dd6e7de5` |
| KIR production Go | 302 | `ff3789cdd13a82f4378fa6cba06cd3bc82d19058f9bf7f8733b698e3db618966` |
| C++ binding production Go | 19 | `6775f725ccbdc6afe9331a3ce16e762cfa48a30f50907b424ad71dd4fdc30ca4` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |
| Native test Go sources (inventory, not execution count) | 1541 | `94076894a9b47b84b1aec17f80e50ab41ee148b74ce5df5a67d10eba5e8a0a11` |
| Operator unit tests and native/public fixtures | 8 | `f1ce31cff9f4d697485940eb3d9ebfbb92c73faab362b84fec8244a909e2856f` |
| Unmodified Kenbi snapshot | 22 | `9e24ce2fd83ab16d9212a763a1beef7d2526154a3bf34fca7ca784cc1198acd5` |

Kenbi binary SHA-256: `1a74e1a79b43ab45245c997bf9c9a237fa0095f44fb9375175356b5c42c81802`.
Release build: Nim 2.2.10, `-d:release`. The source snapshot is identified
independently of later checkout changes; no checker source patch is used.

Ordinary frontend profile: C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Frontend binary SHA-256: `44ddf63ed8d1366fed7d2ed89ef15db6db897423988d4be64c025484c631058f`;
compiler binary SHA-256: `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
The task-local snapshot's complete source/compiler/flags/binary fingerprints
match before reuse; instrumented builds are separate.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64, Valgrind 3.18.1.

## Progress and reproduction

Source plan: **2 closed / 46 partial / 0 pending of 48**. Selected low-level
correspondence: **6 closed / 23 partial / 8 pending of 37**, now **29/37 usable
scopes (78.4%)**, previously 28/37. Managed API inventory: **0 closed / 18 partial /
0 pending of 18**. Catalog version 3 specifies source operator declarations;
row IDs, acceptance goals and layer totals retain version 2's denominator.
The operator row becomes partial. These are work-list counts, not overall
language completion or exhaustive C++ grammar coverage.

Prepare a fresh release checker and isolated temporary/cache directories, set
`KIR_KENBI` to that checker, then run:

```sh
go test -count=1 -v -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ClassOperator.*|ClassesLowering|ClassesDifferential|IntegerOperatorsDifferential|FunctionOverloadsDifferential|ValueMethodOverloadRejections)$'
go test ./internal/sourcecompiler ./internal/sourcecli ./tools/hakuryu ./tools/coverage-report
```

The native harness runs its positive controls and complete implementation gate
before native compilation. Instrumented frontend builds have separate budgets
and never reuse an ordinary frontend snapshot.

Task-local temporary inputs, checker/build snapshots, native binaries and caches
were removed after all verification processes completed. Unique allocated storage
removed: **374,157,312 bytes**, counted once per filesystem device/inode using
allocated blocks × 512, including directory blocks.
