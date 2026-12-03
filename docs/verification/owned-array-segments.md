# Owner-preserving array segments

Run date: 2026-11-14. [API contracts](../cpp-owned-arrays.md#owner-preserving-segment-operations).

`extract`, `erase` and `rotateAt` are connected from Hakuryu source through
validated KIR to native C++. Explicit builtins are `arrayBoxExtractRange`,
`arrayBoxEraseRange` and `arrayBoxRotateAt`. Each mutably borrows
`Array<Box<T>>`; the input binding remains usable afterwards.

Extraction moves the selected owners into an independently owned result vector
and removes their old positions. Surviving and transferred Boxes retain their
identities and payloads. Erasure destroys only the selected Boxes and payloads.
Rotation makes the clipped pivot the first element by rearranging handles.
All three retain the input capacity. No Box/string payload is cloned by these
algorithms, no reference counter is introduced, and cleanup is automatic.

Positions are `int64`, relative to the current array length when negative, and
clipped to `[0, length]` before endpoint arithmetic. Intervals exclude the end,
default to the current length and are empty when the end precedes the start.
Rotation uses a pivot position rather than a modulo shift count. Zero/length
pivots and empty arrays are no-ops. Both signed extremes are ordinary inputs.

Input and positions are prepared exactly once in source order. A completed
scalar snapshot of the receiver is allowed; mutating/consuming that retained
receiver while preparing another argument is rejected. Readonly/moved inputs,
outstanding references and incompatible outer aliases retain their checks.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArraySegments` | 512 rows × twelve payload families = 6,144 cases; nine count observations and 35 intermediate payload observations per case |
| `TestCPPFrontendOwnedArraySegmentsCanonicalIR` | Byte-identical canonical KIR for method and explicit forms across all twelve payload families |
| `TestCPPFrontendOwnedArraySegmentsShapes` | Nine executable graphs: eight compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArraySegmentsRejections` | Thirteen invalid programs: five downstream ownership rejections and eight frontend type/shape rejections |
| `TestCPPFrontendOwnedArraySegmentsAllocations` | 128 integer/long-string lifecycles; one result-buffer allocation for nonempty extraction, no Box/payload copies, empty-extraction/rotation allocation freedom, exact erased-owner release counts and balanced scope cleanup |
| `TestCPPFrontendOwnedArraySegmentsCompilerMemory` | Twenty-five frontend graphs: twelve accepted programs, five downstream ownership-invalid programs and eight frontend-invalid programs |
| `TestOwnedArraySegmentContracts` | Three KIR operations, default/full endpoints, serialization, mutable-borrow inference and malformed KIR rejection |
| `TestOwnedArraySegmentOwnership` | Completed scalar snapshots, separate temporary-factory stages and readonly/live-reference/moved/held-input-mutation rejection |
| `TestOwnedArraySegmentNativeSafety` | Lengths 0..8, nine signed endpoints, all interval pairs, separate direct-owner extraction/erasure models and pivot identity checks: 1,539 operation calls |

The handwritten Go model uses ordinary pointer slices. Extraction partitions
pointer sequences into independent slice buffers, deletion retains the
complement and rotation concatenates two segments. It shares no generated C++
rotate/erase implementation. Twelve families include eight integer widths,
booleans, binary32/64 payload bits and owning strings containing NUL/UTF-8.
Held extracted arrays are re-observed after later source mutations. Counts,
payloads, default/empty/clipped ranges and original source capacity are checked.

Compositions cover scalar self-snapshots, NaN/signed-zero bit preservation,
long-string owners surviving temporary records, input/start/end factories
recording `1,2,3` evaluation order, receiver factories executing once, mutable
record fields, module forwarding, loop-local results, concatenation of extracted
owners and `xs = xs.extract(...)` rebinding. Invalid cases include each readonly
receiver, moved input, mutation of retained input, unsigned/floating positions,
excess/missing operands, builtin type arguments, detached methods, non-owning
input and an incompatible result type.

## Storage and complexity

Nonempty extraction allocates one result vector buffer. Owners move into it
without new Box or character-buffer allocation; an empty extraction allocates
nothing. Erasure/rotation use O(1) algorithm workspace and allocate nothing.
Extraction needs O(selected length) result storage. Each operation requires
O(length) handle work in the general case; erasure also destroys selected
payloads. These hosted APIs do not promise a bounded heap or recoverable
allocation failure.

The allocation probe uses long strings beyond small-string storage. It retains
Box identities across extraction/rotation, verifies one result-buffer allocation
and no release during extraction, and checks exact erasure release counts for
integer Boxes and heap-owning string Boxes. Empty extraction/rotation must
allocate/release nothing. Source capacities remain unchanged and every complete
scope must balance allocations and releases in the counter-enabled runs.

Valgrind replaces global `operator new`/`delete` and bypasses the custom counters.
An initial counter-enabled Valgrind run failed its allocation assertion with
zero observed counter calls despite correct lengths, capacity and Box identity.
Exact count assertions run under Clang O0/O2 UBSan, GCC O2 UBSan and Clang
ASan/UBSan. A separate full-Valgrind binary executes the same 128 lifecycles
with value/length/capacity/identity assertions and independent memory/leak checks;
it does not claim custom-counter cost measurements. Both harness variants pass
mandatory Kenbi analysis before compilation.

## Validation results

The previous 6,144-case owner-array fill/copyWithin/reverse differential passed
all five working native configurations in a fresh-gate/frontend-build batch
(376.074s). The final batch reuses that ordinary frontend only after matching
its complete source, compiler/flags and binary fingerprints.

The twelve-family handwritten-Go differential passed all **6,144 cases** under
Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (57.83s).
Each working configuration checked **55,296 count observations** and **215,040
payload observations**, plus capacity/empty-source flags. Explicit and method
forms produced byte-identical canonical KIR (0.39s).

All **nine executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (56.95s). All **thirteen invalid programs** were rejected at the intended
stage. Existing owner-array insertion also passed all five working native
configurations (41.34s).

KIR contracts, ownership and native safety passed alongside existing range,
layout and array-transfer regressions: **twelve groups in 56.121 seconds**.
Native checks passed GCC O0/O2, Clang O2, ASan, UBSan and full Valgrind.

The corrected **128-lifecycle allocation workload** passed in 11.44s, with
exact counts enabled in four compiler/sanitizer configurations and a separate
full-Valgrind memory run. Its focused batch, including a fresh complete-frontend
Kenbi gate, passed in **122.712 seconds**.

The compiler-memory group passed all **twenty-five graphs** under ASan/UBSan
and full Valgrind (296.97s, including the instrumented frontend build), matching
the ordinary frontend's KIR and diagnostics. Five ownership-invalid programs
produce frontend KIR and are rejected by the downstream KIR validator; eight
programs are rejected directly by the frontend.

The main frontend batch completed six passing groups and the initial
counter/Valgrind instrumentation failure in 575.495 seconds. The corrected
allocation group then passed its focused run. All seven selected groups have
passing results against unchanged production source inventories; the original
batch is not reported as wholly passing.

Source compiler, source CLI, Hakuryu CLI and coverage-report package tests passed.
Production `go vet` passed for KIR, source compiler/CLI, Hakuryu CLI and
coverage-report packages.

Complete frontend gates report **192 translation units / 614 function-name
entries**. Ownership, bounds and initialization are explicitly file-wide for
every unit, with zero findings and zero unsafe vouches. Static positive controls
detect double-free, unvalidated indexing and uninitialized reads before any
C++ compilation, without executing those invalid programs. Generated workloads
have separate three-axis gates. Legacy frontend `memoryFunctions`/`verified`
counters are zero; affirmative scope metadata and controls identify the active
analyses. No finding suppression, reduced analysis axis or deliberate application crash
is introduced.

The CLI example passed a separate Kenbi gate with all mandatory axes explicitly
file-wide across 35 function-name entries, zero findings and zero unsafe
vouches. It returned `42` under Clang O2 ASan/UBSan, UBSan alone and an ordinary
non-PIE build. Full Valgrind reported **zero errors, 8 allocations/8 frees and
zero bytes/blocks at exit**.

LSan controls report an unsupported ptrace environment. Those skips provide
**no leak-free evidence**. Working full Valgrind runs supply leak checks; ASan
uses `detect_leaks=0` independently of its other checks. These are targeted
results, not a claim that every repository test passed.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArraySegments' -count=1 -timeout=35m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestOwnedArraySegment|^TestOwnedArrayRange|^TestOwnedArrayLayout|^TestOwnedArrayTransfer' \
  -count=1 -timeout=15m
```

See the [CLI example](../../examples/owned-array-segments.kirsrc).

Original source-plan totals remain 48 goals (2 complete, 46 partial). Selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending); managed
correspondence remains 18 (all partial). These three method/explicit API pairs
expand existing partial scopes. They do not increase the twenty standard
owner-array free-function names or measure exhaustive C++ syntax support.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
Kenbi was freshly built from a current working-tree snapshot based on revision
`7102b3891caad5124bdcf47b239c021073dceea3`, including seven changed runtime files,
with Checksums 0.2.2. Its 22 runtime source/package files matched the live source
when captured. The source inventory below identifies the actual uncommitted
snapshot rather than attributing it to the base commit.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Frontend source/header inventory (347 files) | `b2132718edff5084c0aeced982528c7c3a659c157a54fdbb463775389abf11c1` |
| KIR production Go inventory (266 files) | `7d4c6ab660f2211bcf98b94b1ed3069db3a3caaaa67d5bcff7a3fe9cc490054b` |
| Checksums 0.2.2 source/package inventory (8 files) | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Checker source/package inventory | `70c37213111a1630c9b78caa6cc3061882d25b3cac057a481d5b66cee969ca29` |
| Checker binary | `fc3da4ebdd327eb7f5c513f96456f7dfe8380ba4648b7e6e80a31e9a6c5516e2` |
| Ordinary frontend binary | `366daf6035f81bb5b3fca3c4533ee8e5b8c5ce57ac4ca86a2b47e712cbc4f56a` |
| Frontend build manifest | `197363882b326255b923e61e3d1f47da6b71e97cfa852329d4f9fc27e7d71e8e` |
| CLI binary | `8d7b26d16e4b80f1a1b2569fff10d8a629009a2486b016aef339bbeb7234ba13` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline. The ordinary frontend manifest matched all
347 current source/header files. Fingerprints identify tested artifacts; they
do not establish checker soundness or whole-language completeness.

## Temporary artifacts

After all writers completed, task-owned generated programs, checker/dependency
copies and binaries, normal/instrumented frontend artifacts, Go/Nim caches,
diagnostic reproductions and logs were removed from the exact task directory,
releasing approximately **378.9 MiB** of allocated storage. Unrelated
temporary directories were left intact.
