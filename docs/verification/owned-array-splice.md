# Ordered owner-array splicing

Run date: 2026-11-14. [API contracts](../cpp-owned-arrays.md#checked-owner-splicing).

`splice(start[, deleteCount[, ...incoming]])` and `arrayBoxSplice` are connected
from Hakuryu source through validated KIR to C++. The receiver is mutably
borrowed; incoming matching `Box<T>` arguments are consumed. The checked result
`{ok, removed: Array<Box<T>>}` independently owns the selected original Boxes.
Original survivors and inserted owners retain their order and identity, with
no Box or string-payload cloning and no reference counter.

The start is a relative/clipped `int64` position. An explicit `int64` removal
count is clipped to zero when negative and to the available tail when excessive.
Omitting the count removes the tail. All operands are prepared once from left
to right; each inserted owner moves before the next operand runs. Completed
scalar snapshots are permitted. Duplicate/moved/borrowed insertions,
outstanding views, held-receiver mutation and incompatible outer aliases remain
rejected.

The result is an independent temporary owner, including when selecting its
`removed` field or choosing between checked splice results with `?:`. Named
record partial moves retain their existing rejection; a mutable named result
can instead transfer its elements through `result.removed.extract(0)`.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArraySplice` | 512 rows × twelve payload families = 6,144 cases; nine count observations, 50 payload observations and checked/capacity flags per case |
| `TestCPPFrontendOwnedArraySpliceCanonicalIR` | Byte-identical canonical KIR for method and explicit builtin spellings across all twelve families |
| `TestCPPFrontendOwnedArraySpliceShapes` | Fourteen executable graphs: thirteen compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArraySpliceRejections` | Sixteen invalid programs: seven downstream ownership violations and nine frontend type/shape errors |
| `TestCPPFrontendOwnedArraySpliceAllocations` | 128 integer/long-string lifecycles: one removed-buffer allocation, no owner/payload clones, reserved insertion/no-op allocation freedom, single source-buffer growth, owner identity and balanced cleanup |
| `TestCPPFrontendOwnedArraySpliceCompilerMemory` | Thirty-three frontend graphs: seventeen accepted programs, seven downstream ownership-invalid programs and nine frontend-invalid programs |
| `TestOwnedArraySpliceContracts` | Omitted/explicit count and zero/one/two/four insertions, serialization, mutable-receiver/consumed-insertion inference, temporary field transfer and malformed KIR rejection |
| `TestOwnedArraySpliceOwnership` | Completed snapshots, per-operand factory lifetimes, consumed insertions, duplicate-owner/live-view/borrowed-input/held-receiver-mutation rejection |
| `TestOwnedArraySpliceNativeSafety` | Lengths 0..8 × nine starts × nine counts × four insertion arities, plus omitted-count cases: 2,997 calls checking actual original/inserted/removed Box identities |

The handwritten Go reference constructs independent pointer slices for the
prefix, inserted owners, removed interval and suffix. It does not reuse the
generated C++ erase/append/rotate algorithm. Families cover eight integer
widths, booleans, binary32/64 payload bits and owning strings containing NUL and
UTF-8. Removed owners are re-observed after later mutations of the input.
Negative/excessive counts, both signed extremes, omitted counts, insertion-only,
replacement, deletion-only and empty/no-op forms are exercised.

Compositions cover named-owner transfers, narrow Box literal context,
NaN/signed-zero bit preservation, temporary/retained record receivers, result
field borrowing and transfer, concatenation, loops, module forwarding, four
insertions and conditional checked results. Receiver/start/count/insertion
factories record `1,2,3,4,5` evaluation order. An earlier snapshot of an incoming
Box may finish before its later transfer; a read after its transfer is rejected.
Other rejection cases cover readonly/moved receivers, duplicate insertions,
mutation of a held receiver, named-record partial movement, unsigned/floating
positions, wrong inserted types, raw payloads, missing positions, explicit
builtin type arguments, detached methods, non-owning input and wrong results.

## Memory and cost

The implementation checks the final size by subtraction before addition,
reserves removed/input buffers before mutating owners, moves the selected
owners out, erases their positions, appends prepared insertions and rotates once.
Multiple insertions therefore require O(length + incoming count) handle work.
The removed result needs O(removed count) storage; rotation uses O(1) workspace.

A nonempty removed result allocates one vector buffer. Existing input capacity
is reused whenever sufficient; growth allocates one input buffer. No Box or
character buffer is cloned by the splice itself. Insertion-only with spare
capacity and empty no-ops allocate/release nothing. Automatic destruction of
the removed result releases only its own remaining owners. Container-size
failure returns an empty failed result with unchanged input, releasing prepared
insertions. The tests use signed numeric extremes without constructing an
enormous vector or deliberately exhausting allocation. Actual heap exhaustion
retains the ordinary hosted profile, not a recoverable bounded allocator.

Exact allocation/release assertions run under Clang O0/O2 UBSan, GCC O2 UBSan and
Clang ASan/UBSan. Valgrind replaces global `operator new`/`delete`, so a separate
binary runs the same 128 lifecycles with value/length/capacity/identity assertions
and full memory/leak checks without claiming custom-counter cost measurements.
Both harness variants receive mandatory Kenbi gates before compilation.

## Validation results

The selected insertion/range/segment/splice KIR regression run passed in
68.337 seconds. A focused splice check passed in 17.116 seconds. After connecting
independent result fields, twelve splice/projection/stable-argument/temporary
owner groups passed in 26.834 seconds. Native checks include GCC O0/O2,
Clang O2, ASan, UBSan and full Valgrind. LSan is explicitly skipped where its
runtime positive control reports an unsupported ptrace environment.

The previous 6,144-case extract/erase/rotate differential and range-mutation
canonical-IR regression passed in 414.493 seconds, including a fresh complete
frontend gate and normal frontend build. Later runs reuse that frontend only
after checking source, compiler/flags and binary fingerprints; generated
programs retain their own gates.

The main source batch passed all **six groups in 565.722 seconds**. Its twelve-
family Go differential passed all **6,144 cases** under Clang O0/O2 UBSan, GCC
O2 UBSan, Clang ASan/UBSan and full Valgrind (70.29s): **55,296 count observations**
and **307,200 payload observations** per working configuration. Method and
explicit forms produced byte-identical canonical KIR (0.68s).

All **fourteen executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (88.02s). All **sixteen invalid programs** were rejected at the intended
frontend/KIR stage. The **128-lifecycle allocation workload** passed four strict
counter configurations and a separate full-Valgrind memory run (11.50s).

The compiler-memory group passed all **thirty-three graphs** under ASan/UBSan
and full Valgrind (281.88s, including the instrumented frontend build), matching
the ordinary frontend's KIR and diagnostics. Seven ownership-invalid programs
produce frontend KIR and are rejected by the downstream validator; nine are
rejected by the frontend itself.

Every C++ compilation is preceded by Kenbi analysis. Full frontend checks cover
**193 translation units / 615 function-name entries**, with ownership, bounds
and initialization explicitly file-wide for every unit, zero findings and zero
unsafe vouches. Static positive controls detect double-free, unvalidated
indexing and uninitialized reads without executing those invalid programs.
Legacy frontend `memoryFunctions`/`verified` counters are zero; affirmative scope
metadata and controls identify the active analyses. No finding suppression,
reduced analysis axis or deliberate application crash is introduced.

The CLI example passed a separate three-axis Kenbi gate over 35 function-name
entries and returned `42` under Clang O2 ASan/UBSan, UBSan alone and an ordinary
non-PIE build. Full Valgrind reported **zero errors, 9 allocations/9 frees and
zero bytes/blocks at exit**.

A newer checker snapshot was built separately after an upstream working-tree
update during validation. With it, the complete frontend gate and canonical-IR
check passed in **104.250 seconds**, and the three splice KIR groups passed in
**14.879 seconds**. Both allocation harness variants received fresh three-axis
gates from this final checker; all four strict compiler/sanitizer counter modes
and the independent full-Valgrind mode passed the same 128 lifecycles again.
The CLI example was also gated, compiled and checked again with the final
checker, retaining `42`, zero Valgrind errors and 9 allocations/9 frees.

Source compiler, source CLI, Hakuryu CLI and coverage-report package tests
passed; production `go vet` passed for KIR and these packages.

LSan skips provide **no leak-free evidence**. Working full Valgrind supplies
leak checks; ASan uses `detect_leaks=0` independently of its other checks. These
are targeted results, not a statement that every repository test passed.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArraySplice' -count=1 -timeout=40m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestOwnedArraySplice|^TestTemporaryOwnerFields$|^TestTemporaryFieldTransfer|^TestStableOwner|^TestOwnerProjections' \
  -count=1 -timeout=15m
```

See the [CLI example](../../examples/owned-array-splice.kirsrc).

Original source-plan totals remain 48 goals (2 complete, 46 partial). Selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending); managed
correspondence remains 18 (all partial). This checked method/builtin pair expands
existing partial scopes. It does not increase the twenty standard owner-array
free-function names or establish exhaustive C++ syntax support.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
Both freshly built checker snapshots use Checksums 0.2.2 and a working tree
based on revision `7102b3891caad5124bdcf47b239c021073dceea3`, including seven
changed runtime files. The final snapshot additionally incorporates the
setjmp-macro token-range correction received during verification and matches
the live 22-file source/package inventory at the final audit. These hashes
identify the actual uncommitted snapshots, not the unchanged base commit.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Frontend source/header inventory (349 files) | `fa0a2999152299c91006048c799ccf3e2cd07d0b175a0b6c1b4ff618a216b817` |
| KIR production Go inventory (269 files) | `9bcb7bd994ca28fe3c0bd4116d671bfd23ed386c926ff30b3bffbe51497848ed` |
| Checksums 0.2.2 source/package inventory (8 files) | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Ordinary frontend binary | `6b4b23f5166ad03300623f88e4d52abc03d73ea2357ca5b7666868e3de4539f6` |
| Frontend build manifest | `cc7002da41c251558fd5ed982914aa4d3c2af62493fc4c0eb3362658fd848670` |
| CLI binary | `146f8a16940fe2cddbd6cd6de9429fe172683d48f54e325b610db087f9d444f1` |
| Initial checker source/package inventory (22 files) | `271217568eaaff1226aef1e3e5379dc8ecde35b74ff111249a1dc236b97169d1` |
| Initial checker binary | `f16e146089e3fc02b7d4c555a0b5f4ca20b0004f3e362be9eed7f418e1cfd1ad` |
| Final checker source/package inventory (22 files) | `1c4d492c1e4d247b100a984bd08553d9361847e9c317062f03d7acb55da09cbc` |
| Final checker binary | `fcdfd82945d83c93030ee543c9121b598c9fb146b41bfddc83a581554627634a` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline. The
ordinary frontend manifest matched all 349 current source/header files.
Fingerprints identify tested artifacts; they do not establish checker soundness
or whole-language completeness.

## Temporary artifacts

After all writers completed, task-owned generated programs, checker/dependency
snapshots and binaries, normal/instrumented frontend artifacts, Go/Nim caches,
preliminary checks and logs were removed from the exact task directory,
releasing approximately **458.9 MiB** of allocated storage. Unrelated
temporary directories were left intact.
