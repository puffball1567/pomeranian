# Integer midpoint, GCD and LCM verification

Date: 2026-11-03

This report covers `midpoint`, `tryGcd` and `tryLcm` for fixed-width integers
and integer-constrained generics. See [the contracts](../cpp-integer-number-theory.md)
and [runnable example](../../examples/integer-number-theory.kirsrc).
Midpoint avoids endpoint-sum overflow and rounds odd differences toward the
first endpoint. Checked GCD/LCM return nonnegative representable results or
`{ok: false, value: 0}`. Signed-minimum magnitudes use unsigned arithmetic;
LCM checks its reduced product before multiplication. Zero cases return normally.

## Executed comparisons

The final `TestCPPFrontendIntegerNumberTheory` run passes:

| Scope | Inputs and observations | Executed native modes |
| --- | --- | --- |
| Integer matrix | 1,202 boundary/seeded/Fibonacci pairs × eight width/signedness families × five full fields × direct/generic variants; additionally all 65,536 8-bit input patterns for both signednesses and both variants | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Effects | 212 signed inputs; one-time ordered operands, conditional effects, source function shadowing, owning result/array/callback/string composition | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Library | 13 signed boundary/interior inputs; separately compiled public C++ client/library and explicitly exported C ABI wrapper | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Example | Expected result 42; signed minimum, unsigned maximum, checked failures and midpoint direction | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Freestanding | 203 signed inputs; separately compiled uninstrumented core with no undefined symbols or writable static storage | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind, core-object audit |

References are handwritten Go using unbounded `math/big` calculations.
Midpoint adds a truncated half-difference to the first endpoint. GCD uses the
Go big-integer implementation, and LCM divides an unbounded absolute product
by the GCD. Mathematical results are compared with the destination range.
Complete success flags and values are compared, not checksums. Cases include
zero operands, signed minima, negative inputs, unsigned maxima, unrepresentable
magnitudes/products, swapped endpoints and consecutive Fibonacci numbers up to
the unsigned-64 range. Finite input counts are not percentages of all inputs
or language features.

## Compiler and profile checks

All **43 module graphs (11 accepted / 32 rejected)** pass ordinary generation,
compiler-self ASan/UBSan and full Valgrind. Instrumented outputs and rejection
diagnostics match ordinary baselines exactly. Accepted graphs include all three
APIs, constrained generics, source aliases/lookup, callbacks, containers and
nominal value fields. Invalid arities, mismatched widths, float/bool/string
operands, insufficient constraints, malformed result records, explicit builtin
type arguments and saved builtin references are rejected.

The previous **57 safe-integer graphs (13 accepted / 44 rejected)** also pass
ordinary generation. These counts overlap and are not distinct syntax counts.
Focused KIR tests cover all eight types, constraints, malformed metadata/shapes,
canonical transport, exact native operand typing, ordered single evaluation,
read-only classification and conditional helper selection. KIR-only tests
generate code without native compilation outside the gated frontend suite.

The source driver accepts the nonallocating operations while retaining explicit
record-field budgets for checked results. Independent tests reject a one-field
budget for GCD/LCM checked records and retain scalar midpoint without that
record requirement. Euclidean helper work depends on inputs and is outside
source loop-entry instrumentation. The core audit establishes tested object
properties, not general WCET or cross-target execution guarantees.

Coverage-report tests pass in **16.009 seconds**. Sourcecompiler, sourcecli,
cppbindings, hakuryu and kir-source package tests, freestanding profile tests
and printf vet pass. The `hakuryu` CLI emits checked KIR and executable C++ for
the example. This is focused verification, not a full-suite or unrestricted
frontend-test vet claim.

## Tools, timing and exclusions

The frontend package passes in **823.096 seconds**, including setup; the root
test takes **731.43 seconds**. Compiler memory checks take **478.84 seconds**,
including ASan/UBSan **348.47 seconds** and full Valgrind **129.71 seconds**.
Five LSan groups are **skipped** after independent runtime controls report the
environment's ptrace diagnostic. These are not leak-free results. ASan uses
`detect_leaks=0`; full Valgrind supplies the executed leak checks. No test
intentionally crashes a native process or exhausts an allocation/loop limit.

Kenbi was rebuilt from a fresh **21-file** source/package snapshot. After
verification, every file matches the committed content of sibling revision
`e20255f436483138d7c331dd54148c3c5341811c`. The source manifest is unchanged
from the beginning of this run despite the sibling repository's commit update.

- Sorted source/package manifest SHA-256:
  `ba01c9aa3c911b6de513436125112223d0bb6fc2617b5d483c0ce157d80bfddd`
- Checker binary SHA-256:
  `f7ec37639a8fef718fc7d334833b1474c1ec60fdd47633de8043acad2963903b`

The pre-compilation gate checks **159 translation units / 537 reported
function-name entries**, with file-wide ownership, zero unchecked names, zero
findings and zero unsafe vouches. Generated programs, linked fixtures, separate
client/library units and core objects pass gates before compilation. Other
static axes remain off in this frontend configuration; function-name counts
are not syntax or source-line coverage. The double-free checker control is
static-only.

## Progress accounting

Source progress remains **2 supported / 46 partial / 0 pending** of 48:
**100% first-use reach / 4.2% closed stated goals**, not overall language
completion. Seven existing scopes expand: `numeric-operations`,
`portable-generics`, `aggregates`, `direct-functions`,
`closures-function-values`, `cpp-freestanding` and `c-abi-exports`.
Three source APIs are added; no broad row is marked complete by these additions.
Collection method counts remain **37 Array / eight Map / 31 string spellings
(76 total)**, with three properties separate. Selected correspondence remains
**6 supported / 20 partial / 11 pending** at the low level and
**0 supported / 18 partial / 0 pending** at the high level. Statuses,
denominators and acceptance goals remain unchanged.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-kenbi>
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendIntegerNumberTheory$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir -run '^Test(IntegerNumberTheory|IntegerSafe|IntegerConversion|CPPStringOperandStaging|ForeignEffectsAnalysis)' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

Task-owned checker snapshots, compiler outputs, caches and logs were removed
after recording the results: **14 temporary roots / 3283 files /
185992331 logical bytes** (about 177.4 MiB). No other temporary prefixes were removed.
