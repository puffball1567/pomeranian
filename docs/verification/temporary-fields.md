# Temporary owning-record field borrows

Date: 2026-11-07.

Checked concrete calls can borrow scalar Box fields of independent temporary
records, including mutable borrows. The whole record remains alive through later
operand evaluation and invocation. Ordinary source transfer, alias, readonly
and live-reference checks remain enforced. See the
[language contract](../cpp-temporary-fields.md).

## Behavioral evidence

The corpus contains 1,550 handwritten Go inputs: 13 boundary/interior values,
the inclusive -512..512 sweep and 512 deterministic signed bit patterns. Main
arithmetic normalizes with remainder 1000. Complete values, embedded-NUL text
and event traces are compared without hashes or tolerances.

| Workload | Observations | Modes |
| --- | --- | --- |
| Source matrix at capacities 0/1/2 | 16 main values, complete NUL/event strings and five values for each of nine scalar payload families; one exact native creation/release and zero surviving native resources or occupied slots | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separately compiled library/client at capacities 0/1/2 | Complete Go-modeled C++ string and scalar C ABI result; one exact native creation/release and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Ordered-local C++ allocation comparison | 128 cycles × 64 iterations of readonly/mutable temporary field borrows and owning-return factories; equal values and observed allocation/release deltas, complete cleanup | Clang O0/O2 and GCC with UBSan |
| Standalone example | Temporary record field passed to a mutable parameter; output 42 | Kenbi before compilation, Clang O2 with UBSan, ASan/UBSan, full Valgrind |

The independent Go models use scalar records, explicit call/event order and
capacity-dependent checked results rather than generated KIR or GC timing.
Payload families cover boolean and signed/unsigned 8/16/32/64-bit integers,
including integer conversion/wrapping boundaries. Typed selected record sources
are transferred as whole values; only the selected independent result is used
by the receiving function.

Cases cover constructors, spreads, selected existing records, nested owning
factories, multiple independent field arguments, copied generic records with
NUL text, callback-local records, loop calls and Box/bounded/native factory
results. Bounded snapshots end before later operands and callee execution,
including the capacity-one slot-reuse case. Source-order event traces distinguish
the record factory, later value operand and receiving call.

The allocation comparison uses handwritten C++ record locals and field
references with the same existing Box representation. It compares actual
allocation/release deltas and balanced cleanup, rather than assuming all
compiler optimizations preserve a fixed allocation count. Allocation hooks are
isolated from sanitizer and Memcheck workloads. The comparison is finite cost
evidence, not a universal throughput, move-elision, heap-bound or WCET claim.

## Acceptance and rejection

Nine formerly rejected source programs become explicit acceptance regressions:
four mixed field calls, one closed generic call, one bounded observation, one
owner-taking bounded factory and two mutable field calls. They pass complete
frontend generation and KIR validation/emission; the matrix additionally executes
the lifetime combinations.

The targeted suite retains 141 source rejections across twelve groups: eleven
new field-lifetime cases, ten owner-argument, eight bounded-snapshot, ten owner-
factory, eleven native-factory, fifteen native-control, twelve native-selection,
twelve native-argument, ten generic-owner, eleven field-argument, sixteen field-
reference and fifteen mutable-field cases. Rejections preserve partial transfer,
readonly mutation, selected-source alias conflicts and subsequent use, live
references, unsupported symbolic/resource signatures, indirect ownership
signatures and escaping references. Direct mutation primitives still require
stable receivers.

Compiler-memory checks process 21 graphs: an accepted two-module main program,
nine accepted single-module promotions, two frontend rejections and nine graphs
accepted by the frontend but subsequently rejected by checked KIR. ASan/UBSan
and full Valgrind compare ordinary frontend JSON/diagnostics byte-for-byte.
Frontend acceptance alone does not establish full language acceptance. No
workload intentionally crashes.

## Checker and memory-tool scope

A freshly built Kenbi gates compilation. Static positive controls must detect
double free, unchecked indexing and uninitialized use. All 161 frontend
translation units / 541 reported function-name entries must then have zero
findings and unchecked overrides, with file-scoped ownership, bounds and
initialization. Its modeled memory-function/verified counters are zero; those
counters do not mean the file-scoped analyses are disabled or count every
proved operation.

Generated programs, fixtures, allocation probes and separate client units use
their existing pre-compilation gates. Generated ownership-only gates do not
inherit the frontend's other analysis axes.

ASan/UBSan runs with `detect_leaks=0` for address/undefined-behavior checks.
Full Valgrind checks all leak kinds with a nonzero error exit. Standalone LSan
receives leak-free credit only after a working intentional-leak control;
unavailable runtimes are skips rather than passes. This is finite verification
for the stated inputs and environment, not a proof for all native contracts,
programs or platforms.

## Reproduction and progress

Use `KIR_KENBI` to select a checker freshly built from the intended source
checkout. The source/runtime test entry is `TestCPPFrontendTemporaryFields` in
`internal/cppfrontendtest`. Workload definitions, independent Go models,
promotions/rejections, separate clients and allocation probes are split by
purpose. The source example is [temporary-fields.kirsrc](../../examples/temporary-fields.kirsrc).

Twelve existing partial scopes expand. The fixed 48-goal source checklist stays
**2 supported / 46 partial / 0 pending**, or 4.2% fully closed and 100% first-use
reach. No denominator or complete-goal status changes. These rates are neither
overall completion nor one-to-one C++ syntax coverage. The separate surface
inventory remains 6 supported / 20 partial / 11 unspecified for the low-level
layer and 0 supported / 18 partial for high-level APIs.

## Recorded result

All named non-LSan groups above passed across focused runs. The source matrix
passed in **115.86s** and separate clients in **98.30s**.
The allocation/compiler-memory follow-up passed in **965.079s**, including
ordinary and ASan/UBSan frontend builds. These are verification wall times,
not program performance figures or a full repository regression.

The focused KIR ownership, field-lifetime, generic, reference and control-flow
units passed in **2.833s**. Six related source compiler/CLI, binding, public
CLI, compatibility CLI and coverage-report packages passed. Printf vet and
formatting checks had no diagnostics. Seven unique LSan groups were skipped
because the runtime control reported ptrace incompatibility; no LSan leak-free
credit is assigned. ASan/UBSan and full Valgrind passed for the stated generated,
client and compiler workloads.

The public CLI produced typed KIR and executable C++ from the standalone
example. Ordinary, ASan/UBSan and full Valgrind executions returned 42. Memcheck
reported zero errors, zero bytes/blocks in use at exit and eight observed
allocations matched by eight frees. The generated CLI unit had zero Kenbi
findings/unchecked overrides, file-scoped ownership for 30 reported function-
name entries and seven verified modeled memory flows. Bounds, initialization,
locks and tagged-union axes were off in that generated probe.

### Source provenance

The checker was rebuilt from a snapshot of 21 Nim/nimble files at base revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Its checkout
also removes a text-only “full safety declaration” suffix from the console
report; that uncommitted change does not alter analysis or JSON. The snapshot
matched the entire current source inventory, rather than claiming a pristine-
commit build.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `65442fde97e3dd24177f358a08ad516442ff45991a037d767b0fad2b68838a79` |
| 288-file frontend source/header manifest | `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed` |
| kir/temporary_owner_fields.go | `37a6479581484490199b0fd287409c19952c62adb03a6ed0300ab61c0c15a54d` |
| kir/stable_owner_arguments.go | `be6477507affc9892083df4d42a928e3210d4565b30e6d8f8757d18056602bc8` |
| kir/owner_call_temporaries.go | `5eb695876e6053e2b59e867bceea7e820ceba32d9795819d001529421fbd67da` |
| kir/ownership_validate.go | `c67c63baabf39ff1c2e2ade847b2d9363692e2fd396c84ecd502a630918adcc2` |
| kir/ownership_effects.go | `913829b7b68bb2ca9c7a9e1670ed0f609853266352230e40ba1f216f2ca2bae8` |

### Temporary artifacts

The task-owned temporary root and marker were removed after result audit:
3,367 files, 335,346,736 logical bytes (319.8 MiB), including checker
build files, frontend binaries, Go/Nim caches, generated programs and logs.
Unrelated temporary files were not selected for cleanup.
