# Box payload callback verification

Run date: 2026-11-12. [API contracts](../cpp-owned-arrays.md#synchronous-payload-callbacks).

This workload covers `arrayBoxTransform`, `arrayBoxRetain` and
`arrayBoxCountIf` from TS-like source through KIR validation/ownership analysis
to native C++. It extends the existing synchronous callback pipeline to
value-only traversal of move-only owner arrays.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayCallbacks` | 512 rows × 11 payload types = 5,632 cases, ten payload observations and seven operation counts per case/configuration |
| `TestCPPFrontendOwnedArrayCallbackShapes` | Nine executable graphs: eight source compositions and one three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayCallbackRejections` | Twelve invalid programs: three downstream ownership violations and nine frontend callback/type violations |
| `TestCPPFrontendOwnedArrayCallbackAllocations` | 128 × two complete counted lifecycles per configuration; exact callback invocation counts/order and allocation/release checks |
| `TestCPPFrontendOwnedArrayCallbackCompilerMemory` | 23 source graphs: eleven valid programs, three downstream ownership rejections and nine frontend rejections |
| `TestOwnedArrayCallbackNativeSafety` | 128 independently constructed KIR→C++ sequences, empty inputs, full traversal, stable original-index compaction and capacity preservation |

The independent handwritten Go oracle stores pointers to scalar payloads,
updates those objects, then selects survivors into an independent pointer slice
by their original indices. It does not model the generated in-place vector
compaction. Cases cover eight integer widths, booleans, binary32 and binary64;
floating observations retain all bits, including NaNs and signed zero. Each
native configuration checks **56,320 payload observations and 39,424 operation
counts**, rather than treating output-line count as language coverage.

The source matrix checks a captured scalar replacement, a captured index
predicate, payload updates, stable survivor order, count/visited/removed results,
post-compaction index reset, retain-none cleanup and empty traversal. Capacity
stays stable. Signed minimum/maximum predicate thresholds and ordinary index
boundaries are included. The native matrix uses Clang O0/O2, GCC, ASan/UBSan
and full Valgrind.

Source compositions cover read-only count on const owners; named, generic and
overloaded callbacks; inferred mutable borrowing through forwarded functions
and owning records; temporary receiver fields; copyable method receivers;
nullable callbacks with proven fallbacks; const scalar captures and source
modules. Rejections cover const mutation, moved receivers, owner/receiver
captures, null callbacks, payload/index/result mismatches, incorrect arity,
extra type arguments and applying owner operations to copyable arrays.

## Ownership and allocation evidence

Callbacks receive scalar values and optionally the original `int64` index.
They cannot obtain a Box handle or reference into vector storage. Captures
must be initialized const bindings with independent copyable value types.
Owner/reference/capability environments are rejected; the context-aware KIR
capture validator admits declared constraints proving copyability and rejects
unconstrained/undeclared type parameters. Callbacks retain the ordinary
nonthrowing function-value policy and require proven non-nullness.

Transform writes existing payloads. Retain keeps survivors in the original
buffer, moving owner handles only towards earlier slots and removing the
remaining suffix after traversal. No future input slot is overwritten before
its predicate runs. Removed owners are released by the end of the operation;
all-kept input avoids self-move assignment. Count borrows read-only. No element
view, callback or capture environment escapes.

The separate counted allocator probe runs with Clang O0/O2 and GCC:

- Count and transform allocate/release nothing in the scalar-capture workload.
- Stable retention of two out of five owners releases exactly three Boxes,
  allocates nothing and retains vector capacity.
- Keep-all releases nothing; keep-none releases exactly the remaining owners.
- Empty traversal invokes callbacks zero times, without allocation or release.
- A native callback counter and decimal index trace require exactly one call
  per original element, in order (`0,1,2,3,4`), for all three operations.
- Independent scalar captures add no allocation. Both complete lifecycles
  balance allocations and releases.

Callback bodies or heap-owning capture copies may perform their normal
allocations; the collection operations do not promise those are free. The
first-use implementation does not admit callbacks receiving Box handles,
element references or owner-bearing capture environments.

## Results

The refreshed-checker run passed all four focused frontend groups in
198.085 seconds, including its fresh complete frontend Kenbi gate. The new
5,632-case Go comparison passed on Clang O0/O2, GCC, ASan/UBSan and Valgrind.
All nine executable source compositions, twelve rejection cases and counted
allocator probes passed with that checker. The focused KIR callback run also
passed with it (15.324 seconds). The final broader KIR regression passed in
98.988 seconds with the initial checker, including all owning-array families,
owning record/borrow validation and native control conditions.

Both checkers required the positive controls and reported **186 translation
units / 599 function-name entries** with ownership, bounds and initialization
explicitly file-wide, zero findings and zero unsafe vouches. Legacy
`memoryFunctions`/`verified` counters reported zero and are not used as evidence
of scope; the affirmative per-unit metadata and controls establish the checks.
Generated programs passed separate Kenbi gates before C++ compilation.

The [CLI example](../../examples/owned-array-callbacks.kirsrc) passed both checker
versions with 36 function-name entries and all three mandatory file-wide axes.
After the updated check it was rebuilt and returned `42` with Clang O2
ASan/UBSan, UBSan alone and an ordinary non-PIE build. Full Valgrind reported
**zero errors, 6 allocations/6 frees and zero bytes/blocks remaining at exit**.
Source compiler, source CLI, command and coverage-report tests passed, as did
production `go vet` for KIR and those tool packages.

LSan controls report an unsupported ptrace environment; those cases were
skipped and provide **no leak-free evidence**. Working full Valgrind runs supply
the leak checks. ASan uses `detect_leaks=0` independently of its other checks.
No deliberate application-crash test was added.

The broader frontend batch passed all **13 groups** in 943.036 seconds:
all five new owner-callback groups, all five previous insertion/range-transfer
groups, and the three existing generic-callback inference/overload/method
matrices. The two compiler-memory groups covered **47 source graphs** under
ASan/UBSan and full Valgrind (23 new and 24 previous). Each of the three
ordinary callback matrices also compared 1,024 inputs × twelve value families
against its existing handwritten generic Go model.

The initial comparison fixture directly captured mutable function parameters
and was correctly rejected by the initialized-const capture rule. It was
changed to capture explicit const snapshots; the independent Go expectations
and production capture restrictions were unchanged. The final full batch and
refreshed-checker reruns use that corrected fixture.

These are targeted integration results, not a claim that every repository test
was run or passed. The separate [known returning-branch Kenbi report](kenbi-returning-branch.md)
remains outside this workload. The updated checker source/package inventory
was compared with the checkout after the final run and remained unchanged.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayCallback|^TestCPPFrontendOwnedArrayInsertion|^TestCPPFrontendArrayCallbackInference$|^TestCPPFrontendArrayCallbackOverloads$|^TestCPPFrontendArrayMethodCallbacks$' \
  -count=1 -timeout=40m
```

The full frontend Kenbi gate precedes every C++ compiler/test build, requiring
file-wide ownership, bounds and initialization scopes plus static positive
controls. Generated programs have separate checks before native compilation.
No finding suppression, safety vouch or intentional crash test is added.

The catalogs keep their original denominators: source plan 48 (2 complete,
46 partial), selected low-level correspondence 37 (6 complete, 22 partial,
9 pending), managed correspondence 18 (all partial). These callback APIs
expand existing partial goals rather than increasing the completion score.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
The initial fresh release checker used Kenbi base revision
`67a40d20961b1a4b2765696fffaf928fe6dd72f9` with `checksums` 0.2.2.
During the run, the checker checkout gained relative-header-path resolution and
nil-file guarding for newer libclang versions in four runtime source files.
A second release checker was built from that updated snapshot. Its separate
source fingerprint below includes these working-tree changes to the same base
revision; no checker source was modified by this implementation.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Initial checker source/package inventory (21 files) | `5ed6ed22e6d90832563309047028086ff7ada95a3074cb5fabe931ac71f29761` |
| Initial checker binary | `a57a75213938d4ae36a551956f1b571a8d03ebe186e95adbe001cfb08a6cf397` |
| Updated checker source/package inventory (21 files) | `d553d4704fedf66e805afd62e21bef6d73fecc3d8ae0de3dfacf64e2352a0f8f` |
| Updated checker binary | `e960684b2c52aab05f43a168728853d6e99b983091f7ceb3b22b3787e4b159d0` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Frontend source/header inventory (335 files) | `50d20fa8a7f1a56661049014a9e32aa0efb2eab106b0e1ee4a7b544fbd26bedf` |
| Ordinary frontend binary | `da6a70e417c08eef58e2b02546b93caacb3cb3e99ae41c48aeceaba3b4ec2dc5` |
| Frontend build manifest | `c129a7242a093b96126d98654824b27a9af0b1c9534997246b65e692c2d0d644` |
| KIR production Go inventory (246 files, excluding tests) | `3e768de5d38d7d64f46d791e4823fa45ad23efd6448c61a2f73efd02db10a420` |
| CLI binary | `4b130e33b03f44b95a36a6aa7ce3cf13e9a60eda76131f350ba4df823f52f37b` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline.
The ordinary frontend snapshot manifest was checked against all 335 current
source/header files. Fingerprints identify the tested artifacts; they do not
establish checker soundness or whole-language completeness.

## Temporary artifacts

Task-owned generated programs, ordinary/instrumented compilers, both checker
source snapshots, dependency sources, Go/Nim caches and raw working logs were
removed after recording results: 3,549 regular files, 405,822,805 logical bytes
(0.38 GiB). Cleanup was limited to the task-owned build tree.
Reproduction uses the repository tests and example, without retained temporary
binaries.
