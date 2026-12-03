# Read-only owner-array value searches

Run date: 2026-11-13. [API contracts](../cpp-owned-arrays.md#read-only-value-searches).

`find`, `findLast`, `findOr` and `findLastOr` now accept `Array<Box<T>>`, with
explicit `arrayBoxFind`, `arrayBoxFindLast`, `arrayBoxFindOr` and
`arrayBoxFindLastOr` forms. A predicate receives an independent payload and an
optional original `int64` index. Forward/reverse scans stop at the first match
in their traversal direction. Results copy payloads; they never transfer a Box
or return a borrowed element reference.

Presence forms return `{ok: boolean, value: T}`, zero initialized on absence.
Fallback forms require a matching payload value, evaluated once after predicate
captures and before any predicate invocation. This evaluation is eager on hits,
misses and empty input. Unknown-null predicates still require a proven fallback;
no invalid-program crash path is tested.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayFind` | 512 rows × twelve payload families = 6,144 cases; ten searches, six presence flags and fifteen value snapshots per case |
| `TestCPPFrontendOwnedArrayFindCanonicalIR` | Byte-identical canonical KIR for explicit and standard source forms across the complete twelve-family fixture |
| `TestCPPFrontendOwnedArrayFindShapes` | Twelve executable graphs: eleven source compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayFindRejections` | Thirteen invalid programs: two downstream ownership rejections and eleven frontend type/callback/capture rejections |
| `TestCPPFrontendOwnedArrayFindAllocations` | 128 lifecycles with hit/miss/first-match modes, forward/reverse short-circuit traces, callable/scalar captures, empty/singleton inputs and balanced cleanup |
| `TestCPPFrontendOwnedArrayFindCompilerMemory` | Twenty-eight compiler input graphs: fifteen valid programs, two downstream ownership rejections and eleven frontend rejections |
| `TestOwnedArrayFindContracts` | Four KIR operations, indexed/unindexed predicates, serialization, ownership/effects and malformed operand/type/metadata checks |
| `TestOwnedArrayFindNativeSafety` | Sizes 0..65, Box identity/order/capacity, forward/reverse searches, exact visits/index traces, input/callback/capture/fallback evaluation order and eager fallback on empty/hit/miss |
| `TestOwnedArrayFindFallbackOwnershipOrder` | Captures-before-fallback moved-state checking for owner-array and ordinary value-array searches |

The handwritten Go oracle searches independent ordinary payload values with
separate forward/reverse loops, without sharing KIR lowering or generated C++
helpers. Twelve families include eight fixed integer widths, booleans, binary32/64
bit patterns and owning strings with NUL/UTF-8. Predicates use ordinary Go equality
for NaNs; value tokens preserve copied NaN/signed-zero payload bits. The native
KIR probe supplies a separate index-dependent predicate and independently
computes short-circuit counts and order-sensitive traces.

Source compositions cover generic and overloaded predicates, method receivers,
nullable callbacks with proven fallbacks, owning-record fields and temporaries,
independent mutation of returned strings, contextual narrow-integer fallbacks,
user function shadowing and module exports/re-exports. Separate input, callback
and fallback factories update a counter to distinguish evaluation stages, both
on matching and empty inputs, for owner and ordinary dynamic arrays. Rejections
include mutation of a held input during fallback preparation, moved receivers,
wrong predicate payload/index/result, null callbacks, missing or incorrectly typed
fallbacks, owner captures, excess operands/type arguments and non-array inputs.

## Ownership, evaluation and cost

Input storage remains read-only borrowed during predicate preparation, fallback
preparation and traversal. Callback captures precede the eager fallback in both
the C++ emitter and moved-state validation. Independent temporary borrows end at
full-expression boundaries, while enclosing unstaged expressions retain the
strongest nested owner use. Ordinary value-array search staging requires recursive
copy proofs, so it cannot hide an owner or a lifetime-bearing reference.

The predicate owns its candidate snapshot. After a match, the result obtains
one additional payload copy from the still-borrowed input. This avoids retaining
a second string copy on every unsuccessful candidate. Search workspace is O(1);
integer payload searches with scalar/callable captures add no algorithm
allocations/releases. Strings, owning captures, eager fallback values and callback
bodies retain their ordinary costs. There is no whole-program bounded-memory
claim.

## Validation results

The differential/canonical/regression integration batch passed all **four groups**
in **674.922 seconds**, including the fresh frontend gate and normal frontend
build. The new search matrix passed Clang O0/O2 UBSan, GCC O2 UBSan, Clang
ASan/UBSan and full Valgrind: **6,144 family/case combinations and 61,440 searches
per working configuration**. The complete explicit/standard fixture produced
byte-identical canonical KIR. Existing read-only owner query checks also passed
6,144 cases per configuration; the callback overload regression passed 1,024
inputs × twelve families against independent generic Go map/fold models.

The twelve executable source graphs passed Clang O0/O2 UBSan, ASan/UBSan and
full Valgrind (75.79 seconds for that group). All thirteen invalid programs were
rejected, including mutation of held input during fallback preparation. The
128-lifecycle allocation probe passed Clang O0/O2 UBSan and GCC O2 UBSan with
zero added integer-search allocations/releases and balanced enclosing cleanup
(5.46 seconds). Existing ordinary fixed-array find differential and owning-value
regressions also passed. The complete source composition/allocation/rejection/
compiler-memory/regression batch passed all **six groups** in **603.824 seconds**.
The compiler-memory group passed all **twenty-eight input graphs** under
ASan/UBSan and full Valgrind, retaining baseline outputs, intended rejections and
diagnostics (336.57 seconds including its instrumented frontend build).

The focused KIR regression passed in **149.280 seconds**, covering owning arrays,
ordinary fixed/dynamic find operations and callback staging. New native searches
passed GCC O0/O2, Clang O2, ASan, UBSan and full Valgrind in that batch. The final
contract/capture/staging unit batch passed in 0.058 seconds, including generic
copy proofs and rejection of owner/reference-bearing captures.

Source compiler, source CLI, CLI command and coverage-report tests passed; the
canonical report test batch took 31.403 seconds. Production `go vet` passed for
KIR, source compiler/CLI, CLI command and coverage-report packages.

Kenbi gates precede every C++ compilation, with file-wide ownership, bounds and
initialization checks, static positive controls, zero findings and zero unsafe
vouches. Frontend gates report **188 translation units / 604 function-name
entries**. Legacy frontend `memoryFunctions`/`verified` counters are zero; the
per-unit affirmative scope metadata and static controls establish which analyses
ran. Generated programs have separate gates. No finding suppression, weakened
diagnostic or intentionally crashing application test is introduced.

The CLI example passed a separate Kenbi gate with 46 function-name entries,
all three mandatory axes explicitly file-wide, zero findings and zero unsafe
vouches. Its legacy flow summary marks four of five memory flows verified and
lists `push_back` as a trusted frontier; it is not a complete formal proof.
The example returned `42` under Clang O2 ASan/UBSan, UBSan alone and an ordinary
non-PIE build. Full Valgrind reported **zero errors, 5 allocations/5 frees and
zero bytes/blocks remaining at exit**.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and provide **no leak-free evidence**. Working full Valgrind runs supply leak
checks; ASan uses `detect_leaks=0` independently of its other checks. Results are
targeted and do not claim that every repository test passed.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayFind|^TestCPPFrontendOwnedArrayQueries$|^TestCPPFrontendArrayCallbackOverloads$|^TestCPPFrontendArrayFind(Differential|Values)$' \
  -count=1 -timeout=35m
```

The [CLI example](../../examples/owned-array-find.kirsrc) demonstrates presence,
eager fallback, forward/reverse selection and independent returned string copies.

The original source plan remains 48 goals (2 complete, 46 partial); selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending), and
managed correspondence remains 18 (all partial). The standard read-only owner-array algorithm spellings increase from ten to
fourteen. This counts distinct API names, not all C++ APIs. These operations expand existing
collection, ownership and callback goals. Workload counts do not measure full
C++ syntax coverage or whole-language completion.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
The checker was freshly built from the Kenbi working tree on base revision
`5fc5118e9807cbdc07c827263f252123b2e03fbc`, including the then-current 0.1.1
updates. Its source/package fingerprint identifies the snapshot; the base
revision alone does not describe all tested checker changes. Its checked runtime
source/package inventory still matched the sibling working tree at completion.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (22 files) | `912696d05e07764f259488eea6b4b47059a5307698a4bc3801cec92c0171f38d` |
| Checker binary | `b4c8d19862209d9e6f1b235b6891488804d33500104e9c1dc64f7616488ec7a5` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Ordinary frontend binary | `8b0a52194ebe19bdda0ef60dd2478f2768b817c5d2aa4133fd290196087510f2` |
| Frontend build manifest | `9340c767b47220cda48eeafcd2542db1bec357175f02bfbcd96b3588e4bfc19f` |
| CLI binary | `4f137098c453c6f9a4d4f481b0dac5b6c5c1deaedb29874df47fc58e0987d29e` |
| Frontend source/header inventory (339 files) | `e96478af8f96f945edbb18e4064d857d7e55684c73f58acd0235034bc7b35034` |
| KIR production Go inventory, excluding tests (258 files) | `2bac788d1a654d38bbee9b682a8fc37487014f4304b1b860605f24a95c9b876e` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for flat
C++/KIR inventories), two-space indentation and no trailing newline. The ordinary
frontend manifest matched all 339 current source/header files. Fingerprints
identify tested artifacts; they do not establish checker soundness or
whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented frontend snapshots,
checker/dependency sources and binaries, Go/Nim caches and raw working logs were
removed after validation: 3,315 regular files, 328,488,676 logical bytes
(313.3 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example; temporary binaries need not
remain on disk.
