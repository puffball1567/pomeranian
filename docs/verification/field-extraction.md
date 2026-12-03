# Ownership transfer from temporary record fields

Date: 2026-11-07.

Direct scalar Box fields of independent temporary owning records can become
independent destination owners. Bindings, reassignment, returns, consuming
calls, owner selections, record construction and field replacement use existing
ownership rules and automatic cleanup. See the
[language contract](../cpp-field-extraction.md).

## Behavioral scope

The main corpus contains 1,550 handwritten Go inputs: 13 boundary/interior
values, the inclusive -512..512 sweep and 512 deterministic signed bit patterns.
Main arithmetic normalizes with remainder 1000. Complete values, embedded-NUL
strings and event traces are compared without hashes or tolerance.

| Workload | Observations | Modes |
| --- | --- | --- |
| Source matrix, capacity 0/1/2 | 19 main values and complete NUL/event strings; seven values for each of nine scalar payload families; exactly one native creation/release, zero surviving native resources and occupied slots | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separately compiled library/client, capacity 0/1/2 | Complete Go-modeled C++ string and scalar C ABI result; one native creation/release and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Ordered-local allocation comparison | 128 cycles × 64 iterations of consumed/stored/returned/repacked field owners; equal values and observed allocation/release deltas with complete cleanup | Clang O0/O2 and GCC with UBSan |
| Generic copy-field regression | A private KIR generic call with consuming metadata preserves the original complete string field, including NUL data | Native O0/O2, Clang O2, ASan, UBSan, full Valgrind |
| Standalone public CLI example | KIR and executable C++ generation; a returned field owner survives its intermediate record and produces 42 | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

Go models use ordinary scalar records, explicit call order and capacity-dependent
checked results independently of generated KIR or Go GC timing. Payload families
cover boolean and signed/unsigned 8/16/32/64-bit integers, including conversion
and wrapping boundaries. The generated code transports through KIR encode/
decode before execution.

Source cases cover saving and reassigning owners, private owning returns,
consuming calls that receive a temporary field, forwarding the extracted Box,
repacking into another owning record, replacing an existing Box field, selecting
Box fields and selecting whole records before extraction. Callback-local
owners, fixed-trip loops, bounded/native consuming factories and existing
mutable field borrows compose. Complete event strings distinguish factory,
later operand and callee evaluation order. Selected whole-record sources retain
their moved-state joins after a field is extracted.

The final C++ call move rule is limited to concrete scalar owner fields.
Copy-value generic fields keep their previous behavior: a separate native
regression checks that the original string member is unchanged after a generic
call carrying consuming metadata. Final and broader field-move emission rules
also produce byte-identical C++ for all six matrix/library configurations in
the resource corpus. This equality concerns generated source, rather than
hash-only behavioral comparison; runtime Go comparisons use complete values.

The allocation probe compares handwritten C++ record locals, subobject moves
and destination owners using the existing Box representation. It samples actual
allocation/release deltas, allowing normal compiler elision, and runs separately
from sanitizer/Memcheck programs. It is finite cost evidence, not a throughput,
universal move-elision, heap-bound or WCET claim.

## Acceptance and rejection

Two formerly rejected programs become explicit acceptance regressions: passing
a temporary field to a consuming function and storing a temporary field in a
Box binding. Both pass frontend generation and checked-KIR validation/emission;
the matrix additionally executes their lifetime patterns across payload types.

The targeted suite retains 163 source rejections across fourteen groups:
eleven new extraction cases, nine previous temporary-field cases, ten owner
argument, eight bounded snapshot, ten owner-factory, eleven native-factory,
fifteen native-control, twelve native-selection, twelve native-argument, ten
generic-owner, eleven field-argument, sixteen field-reference, fifteen mutable-
field and thirteen replacement cases. Rejections preserve named-record partial
moves, source aliases, use after consumption, observed-source transfers,
escaping references, unsupported resource/symbolic factory signatures and
unsupported owner storage. KIR units also reject extraction that consumes a
record while replacing one of that same record's fields.

Compiler-memory checks process 14 graphs: one accepted two-module main program,
two accepted single-module promotions, two frontend rejections and nine graphs
accepted by the frontend but subsequently rejected by KIR. ASan/UBSan and full
Valgrind compare ordinary frontend JSON/diagnostics byte-for-byte. Frontend
acceptance alone does not establish complete language acceptance. No workload
intentionally crashes.

## Kenbi and dynamic-check scope

A freshly built checker gates C++ compilation. Static positive controls must
detect double free, unchecked indexing and uninitialized use. All 161 frontend
translation units / 541 reported function-name entries then require zero
findings and unchecked overrides, with file-scoped ownership, bounds and
initialization. Modeled memory-function and verified counters are zero in that
frontend report; those counters do not mean the file-scoped checks are disabled
or count all proved operations.

Generated programs, fixtures, native copy-field regression, allocation probes
and separate clients retain their pre-compilation gates. The public CLI sample
has zero findings/unchecked overrides, ownership enabled for 30 reported
function-name entries and six verified modeled memory flows. Bounds,
initialization, locks and tagged-union axes are off in that generated-unit probe;
it does not inherit the frontend's other analysis axes.

ASan/UBSan address/undefined-behavior checks use `detect_leaks=0`. Full Valgrind
checks all leak kinds with a nonzero error exit. Standalone LSan receives
leak-free credit only after a working intentional-leak control. Unavailable
controls are skips, never passes. This is finite verification for the stated
inputs and environment, not proof for arbitrary native contracts or platforms.

## Reproduction and progress

Select a freshly built checker with `KIR_KENBI`. The focused source/runtime entry
is `TestCPPFrontendFieldExtraction` in `internal/cppfrontendtest`. Workloads,
independent Go models, promotion/rejection cases, separate clients and allocation
probes are separated by purpose. The generic copy-field regression is
`TestTemporaryFieldTransferGenericCopies` in `kir`. The standalone source is
[field-extraction.kirsrc](../../examples/field-extraction.kirsrc).

Twelve partial scopes expand. The unchanged 48-goal source checklist remains
**2 supported / 46 partial / 0 pending**, or 4.2% fully closed and 100% first-use
reach. No complete-goal status or denominator changes. These are neither
overall completion nor one-to-one C++ syntax coverage. The separate surface
inventory remains 6 supported / 20 partial / 11 unspecified for low-level APIs
and 0 supported / 18 partial for high-level APIs.

## Recorded result

All named non-LSan groups above passed across focused runs. The source matrix
passed in **89.69s**, separate clients in **54.07s** and the
allocation comparison in **3.53s**. The rejection/compiler-memory follow-up
passed in **489.187s**, including ordinary and ASan/UBSan frontend builds.
These are verification wall times, not program performance figures or a full
repository regression.

The focused KIR ownership, extraction, replacement, generic, reference and
control-flow units passed in **0.938s**. The separate native generic copy-field
regression passed in **9.321s**. Six related source compiler/CLI, binding,
public CLI, compatibility CLI and coverage-report packages passed. Printf vet,
formatting and source-integrity checks had no diagnostics.

Eight unique LSan groups, including the generic copy-field regression, were
skipped because the runtime control reported ptrace incompatibility. No LSan
leak-free credit is assigned. ASan/UBSan and full Valgrind passed for the stated
generated, client, kernel-regression and compiler workloads.

The public CLI generated typed KIR and executable C++. Ordinary, ASan/UBSan
and full Valgrind runs returned 42. Memcheck reported zero errors, zero bytes/
blocks in use at exit and eight observed allocations matched by eight frees.
Regenerating the example from the final compiler produced byte-identical C++.

### Source provenance

The checker was rebuilt from a snapshot of 21 Nim/nimble files at base revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Its checkout
also removes a text-only “full safety declaration” suffix from the console
report; that uncommitted change does not alter analysis or JSON. The snapshot
matched the entire current source inventory rather than claiming a pristine-
commit build.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `e216c6647a5a83950b55cde173e7e415cbc4f979ec13087517c967d363815791` |
| 288-file frontend source/header manifest | `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed` |
| kir/temporary_owner_fields.go | `372eacee67f44e1e46f0750d58622196e2d692bce9f749dedcba5c0478713b7c` |
| kir/stable_owner_arguments.go | `683926941d82a447440092ad970cad690073c42e2a4aee3c597be1b72d5ecd31` |
| kir/owner_call_temporaries.go | `f00a8a895d9825ee7281e22179820f5874747717d9f88f885a66f04d638bdad0` |
| kir/owner_selection.go | `5dbcd6728eafd4d6bbf3c4580151aba5b3a543be52f74875a1dc59ffc8c6f3da` |
| kir/ownership_effects.go | `0083d18f540fccc8ae6333bd18bda7ff67b79e6f39cf359b1a7f50bd373f467f` |
| kir/emit_cpp_expression.go | `a60295c0ef8b02afbe7a8c00e9e5e132d1dafaa1527b640b42b461d8fe326640` |

### Temporary artifacts

The task-owned temporary root and marker were removed after result audit:
3,432 files, 382,252,388 logical bytes (364.5 MiB), including checker
build files, frontend binaries, Go/Nim caches, generated source/binaries,
comparison artifacts and logs. Unrelated temporary files were not selected.
