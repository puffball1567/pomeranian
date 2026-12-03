# Copied task arrays and records

Date: 2026-11-07.

Task arguments/results and closed worker helpers accept recursive copied data:
booleans, fixed-width integers, float32/float64, fixed arrays and structural
records containing those types. Source construction/index/field operations and
existing automatic task lifetime compose. See the
[language contract](../cpp-task-data.md).

## Behavioral corpus

The independent handwritten Go corpus has **64 input rows**: 16 boundary IEEE
representations, 32 deterministic raw-bit/complement pairs and 16 additional
signaling/quiet NaN payload pairs. Each row supplies paired binary32/binary64
representations; integer and boolean families interpret the same scalar words
with their explicit widths. Rows are finite cases, not a claim of exhaustive or
uniform input coverage.

Eleven scalar leaf families are exercised: boolean, all eight signed/unsigned
8/16/32/64-bit integers and both floating widths. Each family starts jobs with
three-element array arguments/results and record arguments/results containing
an array and nested boolean/uint64 metadata. **32 observations per family**
compare copied payloads, status flags, metadata and shape information.

The source mutates an input array after launch, mutates a caller record after
launch, copies a Task handle, resets the original handle, joins repeatedly,
changes a previous join result, rebinds a Task parameter by value, selects
between handles and joins null array/record tasks. The Go model uses actual
goroutines with copied typed arrays/structs and publication through a closed
channel. Repeated joins read a stable published value and return ordinary Go
value copies, independently of scheduling and GC timing.

Full unsigned bit patterns represent scalar observations. Floating storage is
compared exactly, including signed zero and NaN payloads; there is no arithmetic,
NaN canonicalization, hash or numeric tolerance on those payloads. Metadata
increment uses ordinary uint64 wrapping in both implementations. Integer
observations preserve the complete uint64 conversion of each signed/unsigned
leaf. Default floating leaves from empty handles must be positive zero.

| Workload | Observations | Modes |
| --- | --- | --- |
| Two-module source matrix | 64 rows × 11 leaf families × 32 observations; canonical KIR transport and by-value Task rebinding inference | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind; controlled TSan |
| Separate library/client | Same full value arrays through public C++ value APIs; private future state hidden from headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Final-state cleanup | 64 native nested-array/record jobs, copied/reset handles and final-reference drop without get; atomic publication and caller-copy isolation | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind; controlled TSan |
| Precompleted-state copy allocation | 22 array/record payload shapes × 128 handle/get copies; zero observed new/delete activity after state setup and balanced enclosing cleanup | Clang O0/O2 and GCC with UBSan |
| Signature-only dependencies | Task payload records with nested zero-length arrays/floats, with no materialized payload expression | Ordinary C++ compilation and rejection of fast/finite-only math |
| Source/public CLI example | A record argument, later caller mutation and a differently shaped record result; result 42 | Kenbi before ordinary, ASan/UBSan and full Valgrind execution |

The cleanup probe opens an atomic gate before dropping final handles and checks
completion afterward; its expected result does not depend on elapsed time. The
allocation probe uses ready promise states without background threads, isolating
handle/value copies from native thread-start and teardown work. Interposition
runs separately from sanitizer/Memcheck programs. These are finite copy/lifetime/
allocation observations, not universal elision, throughput, total-memory, WCET
or real-time claims. Larger values retain their size-dependent copying cost.

## Admission and preserved boundaries

Eight formerly rejected programs become explicit acceptance regressions:
extra/nested scalar record fields, array record members, ordinary record helper
arguments/results, structured Task root arguments/results and a worker-local
fixed byte-array bit cast. This is a general type-tree policy; no fixture names
or particular array dimensions select a different implementation path.

Fifteen new source rejections preserve string, complex, owner, reference and
synchronized-handle exclusions, generic/indirect workers, nested tasks, untaken
Task locals, mismatching argument/result shapes, private Task storage and
scalar-only Channel payloads. Existing Task, native-worker, Channel, numeric and
floating boundary suites remain selected. No application workload deliberately
faults or crashes.

Compiler-memory checks process **24 graphs**: one accepted two-module corpus,
eight accepted single-module promotions, ten frontend rejections and five
frontend-accepted programs rejected by checked KIR. Instrumented frontend JSON
or diagnostics must match the ordinary frontend byte-for-byte. Frontend
acceptance alone is not complete language acceptance.

## Static and dynamic scope

A freshly rebuilt Kenbi CLI gates C++ compilation. Static positive controls
must detect double free, unchecked indexing and uninitialized use. All 161
frontend translation units / 542 reported function-name entries require zero findings and unchecked overrides, with
file-scoped ownership, bounds and initialization. Reported function-name and
modeled-flow counters are recorded separately; they are not interchangeable
with complete operation proof counts.

Generated programs, separate clients and native cleanup/allocation probes retain
their own pre-compilation gates. The public CLI unit reports zero findings/
unchecked overrides, ownership enabled for 33 reported function-name entries
and five verified modeled flows. Its bounds, initialization, locks and tagged-
union axes are off; it does not inherit the frontend's other analysis scope.
Dynamic race checks are independent of static
ownership scope. ASan/UBSan use `detect_leaks=0`; full Valgrind checks every leak
kind with a nonzero error exit. LSan requires its intentional-leak control;
TSan requires its independent race control and stable-layout launcher. An
unavailable control is a skip, not clean leak/race evidence.

## Reproduction and progress

Select a freshly built checker with `KIR_KENBI`. The focused entry is
`TestCPPFrontendTaskData` in `internal/cppfrontendtest`. Fixtures, independent
Go model, promotions/rejections, clients, cleanup, allocation and profile tests
are split by purpose. `TestTaskDataTransportAndProfiles` in `kir` covers typed
transport, rejection boundaries and task-only signature dependencies. The
runnable source is [task-data.kirsrc](../../examples/task-data.kirsrc).

Eight existing partial source scopes expand. The 48-goal source checklist
remains **2 supported / 46 partial / 0 pending**: 4.2% fully closed and 100%
first-use reach. These figures are neither overall completion nor one-to-one
C++ coverage. The selected surface inventory remains 6 supported / 20 partial /
11 unspecified low-level rows and 0 supported / 18 partial high-level rows.
Channels, Task-handle storage/ABI, generic/indirect/nested workers, arbitrary
native shared state and general resource payloads retain their separate limits.

## Recorded result

All named non-LSan groups above passed across focused runs. The matrix/client/
allocation/compiler-memory follow-up passed in **821.596s**, including its Kenbi
gate and fresh ordinary/instrumented frontend builds. The matrix group took
274.82s including the ordinary frontend build, clients 68.05s, allocation probe
32.52s and compiler-memory group 364.80s. Cleanup, signature-profile and example
groups passed in 14.02s, 4.74s and 7.91s. These are verification wall times, not
program performance figures or a full repository regression.

All 64 rows × 11 leaf families × 32 observations matched Go under Clang O0/O2,
GCC, ASan/UBSan and full Valgrind. The source matrix and final-reference cleanup
also passed TSan after working independent race controls. All 24 compiler
graphs passed ASan/UBSan and full Valgrind with byte-identical ordinary frontend
JSON/diagnostics. The 22-shape allocation probe observed no additional C++
new/delete activity after ready-state setup, with balanced enclosing cleanup.

Four unique LSan groups were skipped because the runtime control reported
ptrace incompatibility. No LSan leak-free credit is assigned. The public CLI
returned 42 under ordinary, ASan/UBSan and full Valgrind execution. Memcheck
reported zero errors, zero bytes/blocks in use at exit and six observed
allocations matched by six frees. Final example regeneration produced
byte-identical C++.

Focused KIR task-data, numeric, ownership, task/channel, floating, record and
foreign-effect validation units passed in 0.855s. Six related source compiler/
CLI, binding, public CLI, compatibility CLI and coverage-report packages passed.
Printf vet, Go formatting, documentation links and full checker/frontend source
inventory comparisons passed. Capability reports were regenerated from their
catalogs.

## Source provenance

The checker CLI was rebuilt from its complete 21-file Nim/nimble source
inventory at base revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
The snapshot includes a text-only console-report suffix edit; it does not
alter analysis or JSON. This identifies the compiled inventory rather than
claiming a pristine-commit build. Manifest hashes cover sorted relative
path-to-SHA-256 maps encoded as two-space JSON without a trailing newline.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `71f74744b7f7e3d651e9fb968b1b4de54576ddb28f171ca8deb60c156ba3663f` |
| 288-file frontend source/header manifest | `d08d66a2ebf6b547c844975bf95b76ddcda32bd06f0c97e2283dad27c8862768` |
| kir/task_data.go | `701adf1fd1dc0623cade5620a92945197da266f661db4a42f185203b675d4524` |
| kir/tasks.go | `017c677ceafb9859733a352b66313469b8d204a288f282efdf5d99c1f048fd0f` |
| kir/task_workers.go | `b12e3440ca8307f5d4da131b4b3c254d635db0ff1c065e798f72f4dcfb51073c` |
| kir/task_worker_values.go | `2058470a1be542fb849747fa638299a9f6e733ae5cbbe98e00b26186983eebba` |
| kir/record_emit.go | `aa73d9a8570aec11dce89c8681c4318c6642598911d7ed5d280def9220f70c69` |
| kir/array.go | `9c77b56a0a32de33355a0b28ed99a4baa4ac18cbb2655d01e8ec1f9b9ab84952` |

## Temporary artifacts

The task-owned temporary directory and its locator were removed after the
final audit: 3,353 files, 321,406,903 logical bytes (306.5 MiB).
This includes copied checker sources, compiler caches, generated binaries and
raw run logs. The results and source fingerprints above remain in this report.
