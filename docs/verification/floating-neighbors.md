# Floating sign and neighbor verification

Date: 2026-11-03

This report covers `copySign`, `nextAfter`, `nextUp` and `nextDown` for
float32, float64 and floating-constrained generics. See
[the contracts](../cpp-floating-neighbors.md) and
[runnable example](../../examples/floating-neighbors.kirsrc).
Results retain their input width. Non-NaN results preserve exact bits, including
signed zeros, subnormals and infinities; NaN payloads/signs are unspecified.
Operands run once in source order before the native C++ operation.

## Executed comparisons

The final `TestCPPFrontendFloatingNeighbors` run passes:

| Scope | Inputs and observations | Executed native modes |
| --- | --- | --- |
| Numeric matrix | 16,638 rows × two widths × four operations × direct/generic variants; complete non-NaN bits and NaN classification | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Effects | 256 rows; six/eight ordered mutable-owner calls, ordinary conditional branches, exact results and private-module builtin shadowing | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Library | 256 pairs; separately compiled public C++ client/library and scalar C ABI wrapper, including nested operations | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Example | Expected result 42; sign transfer, zero neighbors, both floating widths and direction consistency | Clang O2 with UBSan, ASan/UBSan, full Valgrind |

Matrix inputs include all 256 ordered pairs of 16 explicit IEEE cases, both
signs and adjacent encodings at every exponent transition, and 4,096 seeded
random rows. The binary32 transition sweep cycles within the binary64 sweep;
rows can repeat and are not a count of distinct floating inputs. This is not
an exhaustive binary32/binary64 domain test or a language-coverage percentage.
Canonical KIR encode/decode/re-encode remains stable.

References are handwritten Go using `math.Copysign`, `math.Nextafter` and
`math.Nextafter32`; binary32 sign transfer combines the original magnitude/sign
bits without widening. C++ returns the target when `nextafter` operands compare
equal, whereas Go's standard function returns the first operand. The reference
implements the documented C++ target-on-equality rule explicitly, including
opposite signed-zero inputs. This is a general semantic rule, not an input-specific
exception. All four outputs are compared separately. NaNs are canonicalized only
in the test observation layer; non-NaN bits are never normalized or compared
with a tolerance. No NaN payload/sign equivalence is claimed.

## Compiler, ownership and profile checks

The checked source pipeline accepts **13 module graphs** and rejects **44**.
Of these rejections, **43** occur in the C++ frontend and one occurs in KIR's
read-only-owner validation. The latter graph intentionally produces raw KIR
successfully; that output cannot pass checked KIR validation or emit C++ through
the source driver. The tests distinguish those stages rather than requiring
every rejection to originate in the frontend.

Compiler-self ASan/UBSan and full Valgrind pass on all **57 raw frontend graphs**
(14 successful raw-KIR outputs / 43 frontend rejections). Outputs, diagnostics
and exit statuses match ordinary baselines exactly, including the graph that
the separate KIR ownership stage must reject. Native execution of that invalid
graph is never attempted. The previous **57 alignment graphs (11 accepted /
46 rejected)** also pass ordinary checked generation. Counts overlap and are
not distinct syntax counts.

Accepted graph scopes include aliases, constrained generic imports, callback
wrappers, fixed-array/record results, nominal value fields, literal context,
normal function/local-callable shadowing and discarded calls. Rejections cover
invalid arities, type arguments, saved builtin references, mixed widths,
integer/bool/string/array arguments, insufficient constraints, wrong result
widths and unsupported floating module constants. These compiler-graph checks
are distinct from the native matrix/effects/library comparisons above.

Focused KIR checks cover all eight concrete operation/width combinations,
constraints, malformed metadata, exact-width staging and ordered single
evaluation. Ten ownership cases preserve sequential transient borrows while
rejecting double consumption, reads after consumption, same-call aliases,
enclosing conflicts, const mutation and mutation with a live lexical reference.
The emitter does not classify the operations as read-only for borrow
optimization: native floating status/errno effects remain possible.

Source-profile tests accept hosted emission and reject floating freestanding
emission for both widths and all four operations. No new allocation, reference
count or manual memory operation is added. Broader FP environments, subnormal
flush-to-zero modes, errno/fenv interfaces and cross-target execution guarantees
remain outside this verification. Owner-bearing calls in conditional expressions
retain their existing restriction; ordinary `if` branches exercise conditional
owner effects here.

Focused KIR tests pass in **0.019 seconds** and profile checks in **0.005 seconds**.
Coverage-report tests pass in **14.324 seconds**. Sourcecompiler, sourcecli,
cppbindings, hakuryu and kir-source package tests and printf vet also pass.
The `hakuryu` CLI emits all four checked KIR operators and executable C++ for
the example. This is focused verification, not a full-suite or unrestricted
frontend-test vet claim.

## Tools, timing and exclusions

Executed on Linux amd64 with Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1,
Go 1.26.10 and Nim 2.2.10 (for the checker build). Native code uses C++20.

The final frontend package passes in **648.616 seconds**, including setup;
the root test takes **532.18 seconds**. Compiler memory checks take **291.68
seconds**, including ASan/UBSan **220.03 seconds** and full Valgrind **71.37
seconds**. 4 LSan groups are **skipped** after independent runtime controls
report the environment's ptrace diagnostic. These are not leak-free results.
ASan uses `detect_leaks=0`; full Valgrind supplies the executed leak checks.
No test intentionally crashes a native process or exhausts an allocation/loop
limit. Complete frontend builds have separate 10-minute ordinary / 15-minute
instrumented deadlines for slow shared hosts; compiler/program execution
deadlines and memory-error criteria are unchanged.

Kenbi was rebuilt from a fresh **21-file** source/package snapshot. After
verification, every file matches both the working source and committed content
of sibling revision `e20255f436483138d7c331dd54148c3c5341811c`.

- Sorted source/package manifest SHA-256:
  `ba01c9aa3c911b6de513436125112223d0bb6fc2617b5d483c0ce157d80bfddd`
- Checker binary SHA-256:
  `51debbc2bab965787fa26fd93248f9dfaecbecbbd2b1d5d0a71cf42f52646afa`

The pre-compilation gate checks **161 translation units / 541 reported
function-name entries**, with file-wide ownership, zero unchecked names, zero
findings and zero unsafe vouches. Generated programs and separate client/library
units pass gates before compilation. Other static axes remain off in this
frontend configuration; function-name counts are not syntax or source-line
coverage. The double-free checker control is static-only.

## Progress accounting

Source progress remains **2 supported / 46 partial / 0 pending** of 48:
**100% first-use reach / 4.2% closed stated goals**, not overall language
completion. Seven existing scopes expand: `floating-point`,
`numeric-operations`, `portable-generics`, `aggregates`, `direct-functions`,
`closures-function-values` and `c-abi-exports`. Four source APIs are added;
no broad row is marked complete by these additions. Collection method counts
remain **37 Array / eight Map / 31 string spellings (76 total)**, with three
properties separate. Selected correspondence remains **6 supported / 20 partial /
11 pending** at the low level and **0 supported / 18 partial / 0 pending** at
the high level. Denominators and acceptance goals remain unchanged.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-kenbi>
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendFloatingNeighbors$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir ./internal/sourcecompiler -run '^Test(FloatingNeighbor|FloatingMath|FloatingMinMaxOwnership|ForeignEffectsAnalysis|CPPStringOperandStaging)' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

Task-owned checker snapshots, compiler outputs, caches and logs were removed
after recording the results: **18 temporary roots / 3500 files /
395189795 logical bytes** (about 376.9 MiB). No other temporary prefixes were removed.
