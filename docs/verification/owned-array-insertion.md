# In-place Box insertion and range transfer verification

Run date: 2026-11-12. [API reference](../cpp-owned-arrays.md#in-place-growth-and-range-transfer).

This workload covers `arrayBoxPush`, `arrayBoxInsert` and
`arrayBoxTransferRange` from TS-like source through KIR ownership analysis to
native C++. Arrays remain owned by their callers. Incoming Boxes transfer once;
range transfer preserves existing owners without cloning their payloads.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayInsertion` | 512 input rows × 11 payload types = 5,632 cases; fourteen payload observations, two lengths and ten-bit flags per case/configuration |
| `TestCPPFrontendOwnedArrayInsertionShapes` | Eight executable source graphs, including a three-file re-export/import graph |
| `TestCPPFrontendOwnedArrayInsertionRejections` | Fourteen invalid programs: six ownership violations and eight frontend type/arity violations |
| `TestCPPFrontendOwnedArrayInsertionAllocations` | 128 × three complete allocation-counted lifecycles per configuration |
| `TestCPPFrontendOwnedArrayInsertionCompilerMemory` | 24 compiler graphs: ten valid programs, six downstream ownership rejections and eight frontend rejections |
| `TestOwnedArrayInsertNativeSafety` | 128 independent KIR→C++ sequences with empty arrays, endpoint insertion, middle-range transfer, signed/unsigned extremes and capacity preservation |

The independent handwritten Go oracle uses pointer slices and ordinary slice
insertion, append and removal. It does not use the generated C++ implementation
or reproduce vector iterator/allocator behavior. The payloads cover signed and
unsigned 8/16/32/64-bit integers, booleans, binary32 and binary64. Floating
observations retain all bits, including signed zero and NaNs. Fourteen payloads
per case give **78,848 payload observations per native configuration**; this is
workload size rather than language coverage.

All four insertion positions for a three-element target and all ten valid
intervals of a three-element source appear in the input grid. Negative/minimum/
maximum signed positions/counts, source-end empty intervals and unsigned maximum
bounds are checked. Observations include the array after insertion and both
arrays after range transfer, their lengths, success flags, self-transfer refusal
and capacity stability. The native matrix uses Clang O0/O2, GCC, ASan/UBSan and
full Valgrind. Source compositions use Clang O0/O2, ASan/UBSan and Valgrind.

Source composition covers mutation inside a loop without consuming the array
binding, consume-mode forwarding through two functions, read-only length
observations in insertion positions, two fields of one owning record,
temporary target/source fields, mixed-width unsigned bounds and empty-vector
aliases. The module graph exports/re-exports/imports the owning alias and all
three operations.

Rejections cover const array mutation, reuse of an owner after failed insertion,
reusing one Box twice, const range targets, conflicting mutable count effects,
mismatched payload/array types, boolean positions, floating counts, incorrect
arity, extra type arguments and insertion into copyable arrays. The ownership
rejections still emit ordinary frontend IR; KIR must reject that IR before native
code emission. Compiler-memory tests compare IR or diagnostics and exit status
against the ordinary compiler under ASan/UBSan and full Valgrind.

## Allocation and ownership evidence

The counted allocator probe is separate from sanitizer/Valgrind interposition.
It runs with Clang O0/O2 and GCC and checks complete scope cleanup:

- After preparing vector capacity and incoming Boxes, push and indexed insert
  add no allocation or release. Existing Box payloads are not copied.
- Invalid insertion releases exactly the incoming Box, with no further
  allocation and no destruction of existing elements.
- A prepared middle-range transfer allocates/releases nothing, preserves source
  survivors and appends the moved owners in order.
- Invalid ranges and valid empty ranges allocate/release nothing. An empty
  range into an unreserved empty target does not reserve a buffer.
- Unreserved nonempty range transfer and insertion into an empty target each
  add one vector-buffer allocation, with no Box allocation/release.
- All three complete lifecycles balance allocations and releases.

Pure KIR contracts additionally check serialization, mutable receiver inference,
consume-mode incoming parameters, rejection of read-only owners/receivers,
malformed metadata and the restricted same-vector intrinsic alias contract.
Range endpoints and combined lengths are formed only after subtractive bounds
checks. Neither range transfer nor insertion exposes a view into vector storage.

## Results

All five new frontend groups and all five previous transfer groups passed.
The 5,632-case insertion/range matrix completed in 363.651 seconds including
its fresh full Kenbi gate and ordinary frontend build. A separate nine-group
integration batch passed in 614.301 seconds, including its fresh gate, the
instrumented frontend build and both compiler-memory workloads. The latter
cover **47 source graphs** in total (24 new, 23 previous). The previous transfer
matrix supplies a further 5,632 independent Go-comparison cases.

The final focused KIR regression passed in 55.108 seconds, including insertion,
transfer, extraction/layout, ownership inference, record ownership and control
conditions. Source compiler, source CLI, command and coverage-report tests
passed, as did production `go vet` for KIR and those tool packages. The source
catalog credits connected frontend files and source-to-native tests, preserving
the existing support statuses and denominators.

Before C++ compilation, Kenbi reported zero findings and unsafe vouches for
**185 translation units / 597 reported function-name entries**, with ownership,
bounds and initialization explicitly file-wide. Legacy `memoryFunctions` and
`verified` counters report zero; affirmative per-file scope and positive controls,
rather than those legacy counters, establish that the required checks ran.
Generated programs passed their own checks before native compilation.

The [CLI example](../../examples/owned-array-insertion.kirsrc) returned `42`
with Clang O2 ASan/UBSan, UBSan alone and an ordinary non-PIE build. Its Kenbi
gate reported 33 function-name entries, all three axes file-wide and zero
findings/vouches. Full Valgrind reported **zero errors, 9 allocations/9 frees,
and zero bytes/blocks remaining at exit**. The correctly typed copyable-array
insertion rejection was also checked independently through the current CLI,
producing a type-contract diagnostic and no generated output.

LSan runtime positive controls report an unsupported ptrace environment. Those
cases were skipped and provide **no leak-free evidence**; full Valgrind provides
the working leak checks. ASan uses `detect_leaks=0` independently of its other
memory checks. No test in this work intentionally crashes a process.

These are targeted regression results, not a claim of a full-repository pass.
The separate [known returning-branch Kenbi report](kenbi-returning-branch.md)
remains outside this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayInsertion|^TestCPPFrontendOwnedArrayTransfer' \
  -count=1 -timeout=30m
```

Every C++ compiler/test build is preceded by Kenbi. Ownership, bounds and
initialization have affirmative file-wide scope checks; static positive controls
must detect double-free, unchecked index and uninitialized use. Generated native
programs have separate Kenbi gates before compilation. No safety vouches,
finding suppressions or intentional process-crash tests are introduced.

The catalogs retain their fixed denominators: source plan 48 (2 complete,
46 partial), selected low-level correspondence 37 (6 complete, 22 partial,
9 pending), managed correspondence 18 (all partial). These operations expand
existing partial rows; test counts do not imply a completion-rate increase.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1.
The fresh release checker uses Kenbi revision
`67a40d20961b1a4b2765696fffaf928fe6dd72f9` and `checksums` 0.2.2.
The copied runtime sources and package manifest were compared with the current
checkout after the native checks and were unchanged. No checker modifications,
finding suppressions or safety vouches were needed.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `5ed6ed22e6d90832563309047028086ff7ada95a3074cb5fabe931ac71f29761` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Checker release binary | `8a9f0eaf1eec6a69989081bedcdeacded1a26d5452fd8c3e130844e04d591094` |
| Frontend source/header inventory (333 files) | `e140058bd71f4c8dbb2e93e5e3970e801bac5ab42903c3b5dd184544cfb5df82` |
| Ordinary frontend binary | `86dcc56d908995e79a63b22f57d84f9a184a83d1073c724ea38fba5293dc669e` |
| Frontend build manifest | `2f0ebb99690ecb13b5dcb87486e5dbde79fb17a9b76fcf7a12eaa79f68a821eb` |
| KIR production Go inventory (244 files, excluding tests) | `f4bcfeb7a7fd93cd7128f3849257d9e5f7f880f2a8c395dddcb07205a4d26dba` |
| CLI binary | `6384a0c758b31f33ac828b4a62ead7d3aaebae066cfed1ed8d4d38d26a070964` |

Inventory hashes use UTF-8 JSON, sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline.
The frontend manifest was checked against the current source/header inventory.
Hashes identify tested artifacts, not checker soundness or language completeness.

## Temporary artifacts

The task-owned generated programs, instrumented compilers, copied checker and
dependency sources, Go/Nim caches and raw working logs were removed after
recording results: 3,332 regular files, 358,381,126 logical bytes
(0.33 GiB). Cleanup was limited to that task-owned build tree.
Reproduction uses the repository tests and example without retained temporary
binaries.
