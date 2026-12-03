# Checked integer alignment verification

Date: 2026-11-03

This report covers `tryBitCeil`, `tryAlignUp`, `tryAlignDown` and `isAligned`
for uint8, uint16, uint32, uint64 and unsigned-integer-constrained generics.
See [the contracts](../cpp-integer-alignment.md) and
[runnable example](../../examples/integer-alignment.kirsrc).
An alignment must be a nonzero power of two. Checked operations return
`{ok: false, value: 0}` on invalid alignment or an unrepresentable result;
the predicate returns false on invalid alignment. Checked bit ceiling maps
zero to one and rejects inputs above the highest representable power of two
before invoking the native bit-ceiling operation.

## Executed comparisons

The final `TestCPPFrontendIntegerAlignment` run passes:

| Scope | Inputs and observations | Executed native modes |
| --- | --- | --- |
| Integer matrix | 1,725 boundary/seeded pairs × four unsigned widths; all 65,536 uint8 value/alignment pairs; all 65,536 uint16 values with cycling power-of-two alignments; seven fields × direct/generic variants | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Effects | 212 signed inputs; one-time ordered operands, conditional effects, function shadowing, private-module lookup isolation, callbacks, containers and complete string results | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Library | 13 uint64 value/alignment pairs; separately compiled public C++ client/library and explicitly exported C ABI wrapper | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Example | Expected result 42; successful rounding, invalid alignments and checked overflow | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Freestanding | 203 signed inputs; separately compiled uninstrumented core with no undefined symbols or writable static storage | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind, core-object audit |

References are handwritten Go using unbounded `math/big` calculations.
Bit ceiling doubles an unbounded power until it reaches the input; alignment
rounding uses division and remainder, independently of native masks. Results
are compared against the destination range. Each direct/generic result
contains all three success flags, their values and the alignment predicate;
comparisons retain every field rather than reducing them to checksums.

Wide cases include every supported power-of-two alignment, neighboring values,
zero, invalid non-power-of-two alignments, unsigned maxima and upward overflow.
The uint16 sweep uses one cycling valid alignment per value: it is not an
exhaustive test of all uint16 pairs. Finite counts are not percentages of all
inputs or language features. Canonical KIR encode/decode/re-encode remains stable.

## Compiler and profile checks

All **57 module graphs (11 accepted / 46 rejected)** pass ordinary generation,
compiler-self ASan/UBSan and full Valgrind. Instrumented outputs and rejection
diagnostics match ordinary baselines exactly. Accepted graphs include aliases,
constrained generics, normal function-name shadowing, callback wrappers,
owning result arrays, nominal value fields and discarded calls. Rejections
cover invalid arities, signed/float/bool/string operands, mismatched widths,
insufficient generic constraints, malformed result shapes, explicit builtin
type arguments and saved builtin references.

The previous **43 midpoint/GCD/LCM graphs (11 accepted / 32 rejected)** also
pass ordinary generation. These counts overlap and are not distinct syntax
counts. Focused KIR tests cover all four unsigned types, function-aware
constraints, malformed metadata, operand/result shapes, conditional helper
selection, exact native operand typing, ordered single evaluation and read-only
classification. KIR-only tests generate source without native compilation.

The nonallocating source profile accepts all four operations. Checked records
retain their two-field budget; independent tests reject a one-field budget
and accept the scalar predicate without a result record. The operations add no
dynamic storage or manual memory management. Integer offset alignment does not
establish pointer provenance, actual object/device alignment, heap/stack bounds
or WCET. The core audit establishes tested object properties, not unrestricted
bare-metal or cross-target guarantees.

Coverage-report tests pass in **18.703 seconds**. Sourcecompiler, sourcecli,
cppbindings, hakuryu and kir-source package tests pass. Focused KIR tests take
**0.135 seconds** and profile checks **0.008 seconds**. Printf vet passes for
these packages, KIR and cppfrontendtest. The `hakuryu` CLI emits checked KIR
and executable C++ for the example. This is focused verification, not a
full-suite or unrestricted frontend-test vet claim.

## Tools, timing and exclusions

The frontend package passes in **686.595 seconds**, including setup; the root
test takes **576.16 seconds**. Compiler memory checks take **309.24 seconds**,
including ASan/UBSan **229.66 seconds** and full Valgrind **79.23 seconds**.
Five LSan groups are **skipped** after independent runtime controls report the
environment's ptrace diagnostic. These are not leak-free results. ASan uses
`detect_leaks=0`; full Valgrind supplies the executed leak checks. No test
intentionally crashes a native process or exhausts an allocation/loop limit.

Kenbi was rebuilt from a fresh **21-file** source/package snapshot. After
verification, every file matches both the working source and committed content
of sibling revision `e20255f436483138d7c331dd54148c3c5341811c`.

- Sorted source/package manifest SHA-256:
  `ba01c9aa3c911b6de513436125112223d0bb6fc2617b5d483c0ce157d80bfddd`
- Checker binary SHA-256:
  `c91f91b842cf430c29bf20bdde4d569129cca7c655da91abe6f129648bd4bed7`

The pre-compilation gate checks **160 translation units / 539 reported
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
Four source APIs are added; no broad row is marked complete by these additions.
Collection method counts remain **37 Array / eight Map / 31 string spellings
(76 total)**, with three properties separate. Selected correspondence remains
**6 supported / 20 partial / 11 pending** at the low level and
**0 supported / 18 partial / 0 pending** at the high level. Statuses,
denominators and acceptance goals remain unchanged.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-kenbi>
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendIntegerAlignment$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir -run '^Test(IntegerAlignment|IntegerNumberTheory|IntegerSafe|BitShape|CPPStringOperandStaging|ForeignEffectsAnalysis)' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

Task-owned checker snapshots, compiler outputs, caches and logs were removed
after recording the results: **14 temporary roots / 3283 files /
186302734 logical bytes** (about 177.7 MiB). No other temporary prefixes were removed.
