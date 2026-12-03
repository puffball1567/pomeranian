# Owning array rearrangement and removal verification

Run date: 2026-11-12. [API reference](../cpp-owned-arrays.md).

This workload covers `arrayBoxSwap`, `arrayBoxMove`, `arrayBoxTruncate` and
`arrayBoxClear` from TS-like source through C++ frontend, KIR ownership and
native C++. They use inferred mutable borrowing and automatic destruction;
users do not write move expressions, frees or lifetime annotations.

## Workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayLayout` | 512 input rows × 11 payload types = 5,632 cases; 84,480 payload observations plus checked flags, remaining length and clear count per native configuration |
| `TestCPPFrontendOwnedArrayLayoutShapes` | Seven source graphs: temporary arrays, stable record fields, transitive mutable calls, receiver-dependent positions, loop reuse, unsigned extremes and source type/function re-export |
| `TestCPPFrontendOwnedArrayLayoutRejections` | Twelve invalid source programs: const mutations, moved arrays, incompatible aliases, invalid receiver/arity/index/type arguments |
| `TestCPPFrontendOwnedArrayLayoutAllocations` | 128 complete lifecycles, counts checked after each operation, including self-position operations, failures, exact suffix/survivor destruction and buffer reuse |
| `TestCPPFrontendOwnedArrayLayoutCompilerMemory` | 21 compiler graphs: 9 valid programs, 5 downstream ownership rejections and 7 frontend type/syntax rejections |

The independent handwritten Go oracle stores pointers and moves them with
ordinary slice assignment and overlapping `copy`; generated C++ uses swap and
rotation. Each case observes all five payloads after swap, move and truncation.
The inputs cover every valid pair of positions in a five-element array,
negative/minimum/maximum signed indices, zero/equal/oversized lengths and empty
operation behavior. Composition cases add maximum `uint64` and narrow unsigned
positions and lengths. The eleven payload types are signed/unsigned 8-, 16-,
32- and 64-bit integers, booleans, binary32 and binary64. Floating values retain
all bits, including NaNs and signed zero; no JS-style coercion is used.

The native scalar matrix runs Clang O0/O2, GCC, ASan/UBSan and Valgrind.
Composition graphs run Clang O0/O2, ASan/UBSan and Valgrind. Counted allocator
interposition is isolated from instrumentation and runs Clang O0/O2 and GCC.
It requires six initial allocations for five Boxes and their reserved buffer;
swap/move, including same-position cases, change neither allocation nor release
counts. Invalid operations also change neither count. Truncation from five to
three releases two owners, repeated truncation releases none, clear releases
three survivors and repeated clear releases none. Refilling the retained empty
vector allocates five Boxes without another buffer allocation. Every completed
lifecycle balances allocations and releases.

The C++ frontend runs all 21 graphs under ASan/UBSan and full Valgrind, matching
IR or rejection diagnostics and exit status against the ordinary compiler.
The previous eleven owning-array groups run in the same batch, adding 47
instrumented compiler graphs and two separate 5,632-case scalar matrices.
KIR tests check transport, mutable-borrow inference, mutation/effect propagation,
read-only rejection, arity/types and unrelated metadata. No Kenbi safety vouch,
finding suppression or intentionally crashing application test is introduced.

## Results

All 13 final native/source-rejection groups passed in 293.066 seconds after
the renderer correction described below. Their three handwritten Go matrices
total 16,896 typed cases per native configuration; 5,632 exercise the new APIs.
The three compiler-memory groups had separately passed all 68 graphs under
ASan/UBSan and Valgrind using the same unchanged C++ frontend sources and binary.
Those 68 checks exercise frontend IR/diagnostics, not the Go C++ renderer changed
by the correction. No second instrumented frontend build is implied.

| New group | Result | Duration |
| --- | --- | --- |
| Counted allocations | PASS | 3.85 s |
| Eleven-type layout matrix | PASS | 27.34 s |
| Seven source compositions | PASS | 35.30 s |
| Twelve source rejections | PASS | 0.03 s |
| Compiler memory, 21 graphs | PASS | 33.62 s, in the earlier instrumented batch |

The recovered batch exposed a renderer defect in the unchanged forwarding
fixture: a conditional with an owned operation emitted `if ((count == 3))`,
which Clang rejects under `-Werror,-Wparentheses-equality`. The common C++ condition
formatter now removes one existing outer pair for binary equality, handles
helper-call conditions without cutting their names, and is shared by statement
if/while and ownership-bearing conditional expressions. No warning was disabled
and the original fixture was retained. `TestCPPControlConditionsNative` also
checks integer equality with a borrowed Box branch, floating equality (including
signed zero and NaN) in statement if, and an equality-controlled while loop.

Final KIR ownership/borrow/record and condition regressions passed (29.951 s).
The independent layout native test passed (10.95 s), and the condition native
regression passed (10.86 s), each using GCC O0/O2, Clang O2, ASan, UBSan and full
Valgrind. The complete frontend gate checked 182 translation units and 591
reported function-name entries on ownership, bounds and initialization; all
positive controls passed. The final native rerun revalidated that gate before
reusing the fingerprint-checked ordinary frontend binary. Interrupted attempts
with no completed gate result are excluded from the evidence.

LSan runtime controls reported the active ptrace limitation and were skipped;
no leak-free evidence is attributed to them. Working ASan/UBSan and Valgrind
checks passed. Coverage-report, source compiler and source CLI tests passed
(12.987 s, 0.037 s and 0.011 s). Production-package `go vet` passed for KIR, the
report generator, source compiler and CLI. Previously documented frontend test
oracle vet diagnostics were not suppressed or included in this production-only
vet result. This focused report does not claim a full repository regression
pass; the separate [known Kenbi returning-branch report](kenbi-returning-branch.md)
remains independent of this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArray.*$' -count=1 -timeout=40m
```

All frontend C++ compilation is preceded by the full Kenbi gate and ownership,
bounds and initialization positive controls. Generated programs have their own
Kenbi checks before compilation. Instrumented compiler builds are separate from
native-program instrumentation. LeakSanitizer supplies evidence only if its
runtime control passes; Valgrind remains the independent Linux leak check.

The fixed catalogs retain their existing goals and totals: original source plan
48 entries (2 complete, 46 partial), low-level correspondence 37 (6 complete,
22 partial, 9 pending), managed correspondence 18 (all partial). These additions
expand existing partial goals rather than changing their denominators. Test
case counts are workload evidence, not whole-language completion percentages.

## Build identity

The release checker was built from base revision
`ff75a5db81d1badb37a546f8efb104499653bb28` plus its current SHA-1 dependency/import
migration, using `checksums` 0.2.2. The 20 runtime source files were compared
again with the checkout after the final test. Dependency declarations were also
unchanged. The checkout's package test-runner metadata changed during the run;
the actual copied manifest used to build the checker is included in its
21-file source/package inventory below. No Kenbi code or safety vouch was
changed for this implementation.

Checker source/package inventory (21 files) SHA-256:
`83400a992cbb8acceed9d22e0e50b56a1879ab57f60cbe068207be263b4ba7ea`.

Checksums 0.2.2 source/package inventory SHA-256:
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Checker binary SHA-256:
`03fd7714a738dc8399df3460c61f8d41333f0811973f219b8bc2ba427f8db82b`.

Frontend source/header inventory (327 files) SHA-256:
`08484dc3c99c04a43f78bf848685403408772d409b2c79d5be0dad7ed95844eb`.

Ordinary frontend binary SHA-256:
`d72a314b194d6c41d02c93086384e95c0a6bbbc25e559bc278f8bcb39ee68b7f`.

Frontend manifest SHA-256:
`6a5390da202d179ffb5f9ddeb5699818c8205a81029cd5059c92c9eeb3788b64`.

Final KIR production Go inventory (238 files, excluding tests) SHA-256:
`d84466b6f0404f30a1168572c41f51beabde1e1387b6333613b0e5ef9d31e505`.

Final CLI binary SHA-256:
`7b9a2a87add80d4a1d830886cc801dca4bf7524fbb2d4e3fd032de4114b09837`.

Inventory hashes use UTF-8 JSON with sorted relative filename keys (basenames
for flat C++/KIR inventories), two-space indentation and no trailing newline.
Fingerprints identify tested artifacts; they are not proof of checker soundness.
The earlier compiler-memory batch used the same C++ inventory; only the Go
renderer changed afterward.

The runnable CLI example returned `42` under ASan/UBSan and an ordinary UBSan
build. Full Valgrind reported zero errors, zero bytes/blocks remaining at exit,
and ten allocations/ten frees. The final CLI emits byte-identical example C++.
Its separate Kenbi check covered all 33 reported functions file-wide on the
three required axes, with zero findings/vouches. Kenbi records four verified
flows out of five and a `push_back` trusted frontier; this local checker metric
is not whole-language implementation coverage.

## Temporary artifacts

The task-owned build tree, copied checker/dependency sources, generated programs,
Go/Nim caches and raw working logs were removed after recording the results:
3,471 regular files, 503,474,071 logical bytes (0.47 GiB).
Reproduction uses repository tests and examples, without retained task binaries.
