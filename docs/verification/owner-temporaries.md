# Independent owner arguments and scalar Box snapshots

Date: 2026-11-06.

Independent Box, bounded-owner and flat owning-record values can feed checked
concrete calls, including native-backed factories. The compiler retains owner
arguments through later operands and invocation, while independent scalar
observations end temporary ownership before the next staged operand. See the
[language contract](../cpp-owner-temporaries.md).

## Workloads and observable behavior

The main corpus uses 1,550 handwritten Go inputs: 13 boundary/interior values,
the inclusive -512..512 sweep and 512 deterministic signed bit patterns.
Arithmetic normalizes with remainder 1000. Complete numeric observations,
embedded-NUL strings and event traces are compared without hashes or tolerance.

| Workload | Evidence | Modes |
| --- | --- | --- |
| Source argument matrix at capacities 0/1/2 | 21 observations, complete strings/events, zero surviving slots/native resources, exactly one native construction and release per iteration | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separately compiled library/client at capacities 0/1/2 | The complete Go-modeled string through C++ and an independent scalar C ABI result; one native construction/release and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Ordered-local allocation comparison | 128 cycles × 64 iterations of direct/nested Box, mutable Box, consumed record and bounded owner calls; equivalent handwritten C++ values and observed allocation/release deltas | Clang O0/O2 and GCC with UBSan |
| Minimal example and public CLI | Typed KIR and executable C++ generation; output 42 | Kenbi before compilation, Clang O2 with UBSan, ASan/UBSan, full Valgrind |

The independent Go model owns explicit bounded slots and checks release and
read validity. Ordinary boxes/records are represented by scalar Go values;
resource lifetime expectations do not depend on Go GC timing or generated KIR.
A native object in the mixed call remains observable through the callee, then
its creation/release counters balance at the full-expression boundary.

Positive cases include constructors, nested owning factories, whole-owner
selections, selected readonly source bindings used to create a mutable independent
result, owning-record construction/spread, copied generic records with NUL text,
callback-local owners and fixed-trip loop calls. Mixed native/resource calls and a native factory taking a temporary Box use
the same independent-owner proof.

The pool model distinguishes an owner retained through the callee from a copied
observation whose temporary slot is released before later operands. It covers
exhaustion with two retained arguments, selected existing inputs, mutable and
consuming calls, nested pass-through factories and pre-callee slot reuse.
Capacity-zero behavior and exhaustion remain checked failures rather than
intentional traps.

The allocation probe reuses the same existing owner representations in its
handwritten C++ path. It compares actual allocation/release deltas and balanced
cleanup, including cases where optimization can remove allocations. It is
separate from sanitizer/Memcheck programs. This is finite allocation evidence,
not a throughput, universal move-elision, total-heap or WCET claim.

## Acceptance, rejection and compiler memory

Fifteen previously rejected programs now have explicit acceptance regressions.
Their complete sources pass frontend generation and KIR validation/emission.
The new matrix additionally executes the corresponding lifetime combinations.

The targeted suite retains 106 source rejections across nine groups: ten owner
argument, nine bounded snapshot, eleven owner-factory, eleven native-factory,
fifteen native-control, twelve native-selection, twelve native-argument,
eleven generic-owner and fifteen field-argument cases. Boundaries include
conflicting aliases, readonly mutation, live-reference conflicts, caller use
after transfer, partial field consumption, nonstable field borrows in ordered
calls, symbolic/resource generic signatures, captures and indirect ownership
signatures. KIR units additionally exclude unsupported reference/shared/task/
channel input lifetimes.

Compiler-memory checks process 28 module graphs: the accepted two-module main
program, fifteen accepted single-module promotions, two frontend rejections and
ten frontend-accepted graphs subsequently rejected by KIR. Ordinary frontend
JSON/diagnostics are compared byte-for-byte with ASan/UBSan and full Valgrind.
Frontend acceptance alone does not earn language-level acceptance. None of these
workloads intentionally crashes.

## Kenbi and dynamic-check scope

The freshly built checker gates C++ compilation. Its static positive control
must detect double free, unchecked indexing and uninitialized use. The full
frontend inventory must then have zero findings and unchecked overrides, with
ownership, bounds and initialization scoped to all 161 translation units /
541 reported function-name entries. Its modeled memory counters are zero;
those counters do not represent disabled file scope or a count of all proved
operations.

Generated programs, fixtures, allocation probes and separate client units have
their existing pre-compilation gates. Generated ownership-only gates do not
inherit the frontend's other analysis axes. The public CLI example has zero
findings/unchecked overrides, ownership enabled for 29 reported function-name
entries and six verified modeled flows. Bounds, initialization, locks and tagged
unions are off in that generated-unit probe.

ASan/UBSan uses `detect_leaks=0` for address/undefined-behavior evidence. Full
Valgrind checks every leak kind with a nonzero error exit. Standalone LSan
workloads receive leak-free credit only after a working intentional-leak
control. An unavailable control is recorded as a skip, never as a pass.

This evidence covers the stated finite inputs and target environment. It does
not establish arbitrary native-contract correctness or all-platform safety.

## Reproduction and progress

Use a freshly built Kenbi from the intended source checkout through
`KIR_KENBI`. The focused source/runtime entry point is
`TestCPPFrontendOwnerTemporaries` in `internal/cppfrontendtest`. It runs the
Kenbi gate before compiling the frontend or generated programs. The minimal
source is [owner-temporaries.kirsrc](../../examples/owner-temporaries.kirsrc).
Independent Go models, workload definitions, negative cases, allocation probes
and client compilation are separated by feature in that test package.

The fixed source checklist remains **2 supported / 46 partial / 0 pending**:
4.2% fully closed goals and 100% first-use reach. Twelve partial scopes expand;
no whole-goal status or denominator changes. This is not an overall completion
or one-to-one C++ syntax percentage. The separate surface inventory remains
6 supported / 20 partial / 11 unspecified for the low-level layer and
0 supported / 18 partial for high-level APIs.

## Recorded result

All named non-LSan groups listed above passed across focused runs. The
source/runtime matrix passed in 44.06 seconds and separate clients in 51.15
seconds. The allocation follow-up passed Clang O0/O2 and GCC; its group took
168.47 seconds including ordinary frontend compilation. The final accepted-
input/compiler-memory follow-up passed in **476.038s**, including ordinary
and ASan/UBSan frontend builds. These are verification wall times, not program
performance comparisons or a full repository regression.

The focused KIR ownership/sequencing/generic/reference/control-flow units passed
in 0.829 seconds. All six related source compiler, source CLI, binding, public
CLI, compatibility CLI and coverage-report packages passed; printf vet and
formatting checks reported no diagnostics. Seven unique LSan workload groups
were skipped because their runtime control reported ptrace incompatibility.
No LSan leak-free credit is assigned. ASan/UBSan and full Valgrind passed for
the stated generated, client and compiler workloads.

The public CLI example produced 42 under ordinary execution, ASan/UBSan and
full Valgrind. Memcheck reported zero errors, zero bytes/blocks in use at exit
and eight observed allocations matched by eight frees.

### Source provenance

The checker was rebuilt from a snapshot of 21 Nim/nimble files at base revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
The source checkout also removes a text-only “full safety declaration” suffix
from its console report. That uncommitted change does not alter the analysis
or JSON format. The snapshot matched the complete current source inventory,
rather than claiming an exact pristine-commit build.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `1ee7dccb6ad6fd79ed5293b2f56ade452f8d806711c3b8e3376a8c752a25ca01` |
| 288-file frontend source/header manifest | `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed` |
| kir/owner_call_temporaries.go | `85667abb25d123dbea62a77c9c3178a3d59cfac5d3d8e095c63268fdff2cb842` |
| kir/call_arguments_cpp.go | `17149ff2fd179e388acc70a864dcf4c2dc281ab9c806dfb90bab045c642763bf` |
| kir/stable_owner_arguments.go | `2bd426d42c36fd89cefd959177101c05a1cf94206f6c5dc635af6b2a00fcf6d3` |
| kir/stable_bounded_snapshots.go | `76b42a3ae5733fa22a750c697395aa830d51896a145d9edca523c62b43acdbd3` |
| kir/foreign_effects.go | `38e73263b9c886508a4df16a14e18e8b6ae93cd72fc93dd4f485c860a71f6779` |
| kir/ownership_validate.go | `f69e1904148628172dd0ae40e64a8bf63e1a93e678e624e2339b2dde3eae2825` |

### Temporary artifacts

The task-owned temporary root and its marker were removed after result audit: 3,452
files, 440,605,447 logical bytes (420.2 MiB), including frontend
binaries, checker build/cache files, Go cache, generated programs and logs.
Unrelated temporary files were not selected for cleanup.
