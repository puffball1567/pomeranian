# Standard owner-array algorithms and read-only visitors

Run date: 2026-11-12. [API contracts](../cpp-owned-arrays.md#standard-algorithm-names).

The source frontend dispatches ten standard algorithm names by checked input
type: `map`, `flatMap`, `reduce`, `reduceRight`, `findIndex`, `findLastIndex`,
`some`, `every`, `countIf` and `forEach`. For `Array<Box<T>>`, callbacks receive
independent payload values and the array is read-only borrowed. Ordinary value
arrays retain their snapshot semantics. User-declared same-name functions retain
lexical precedence. `filter` and `toSorted` do not implicitly clone owners.

`forEach` and `arrayBoxForEach` share the new `dynamic-box-for-each` KIR operation.
Visitors return `void`, may take an original `int64` index, and must satisfy the
existing non-null and recursively copyable capture requirements. They cannot
capture an owner or obtain an element alias through this API.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedAlgorithmsMap` | 512 rows × twelve payload families = 6,144 cases, six maps/flatMaps per case; independent output mutation, original payload snapshots and capacity checks |
| `TestCPPFrontendOwnedAlgorithmsFold` | 512 × twelve = 6,144 cases, six forward/reverse folds per case with scalar, payload and record accumulators |
| `TestCPPFrontendOwnedAlgorithmsQueries` | 512 × twelve = 6,144 cases; original indices, short-circuit predicates, empty/singleton inputs and unchanged payloads |
| `TestCPPFrontendOwnedAlgorithmsForEach` | 512 × twelve = 6,144 cases; observable count, original-index trace and five payload positions |
| `TestCPPFrontendOwnedAlgorithmsCanonicalIR` | Byte-identical canonical KIR for standard versus explicit map, fold and query source graphs |
| `TestCPPFrontendOwnedAlgorithmsShapes` | Twelve executable graphs: eleven source compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedAlgorithmsRejections` | Thirteen invalid programs: one downstream ownership rejection and twelve frontend type/callback/capture rejections |
| `TestCPPFrontendOwnedAlgorithmsAllocations` | 128 lifecycles; standard/explicit/captured visitors, exact visit order, empty/singleton inputs, payloads/capacity and balanced cleanup |
| `TestCPPFrontendOwnedAlgorithmsCompilerMemory` | Thirty graphs: seventeen valid programs, one downstream ownership rejection and twelve frontend rejections |
| `TestOwnedArrayForEachNativeSafety` | Sizes 0..65; read-only ownership, Box identities/order/capacity, callback counts and original-index traces |
| Callback staging unit tests | Independent transient borrows; stable input borrows; transfers and outer aliases; captures-before-seed ordering; recursive and generic copy proofs |

The four standard-name matrices compare results against handwritten Go operating
on independent ordinary values. They reuse the explicit-API oracles, without
sharing source lowering, KIR construction or generated C++ helpers. Twelve
families include eight fixed integer widths, booleans, binary32/64 bit patterns
and owning strings with NUL/UTF-8. Floating checks use value copies or explicit
predicates, retaining the reference treatment of NaNs and signed zero. These
counts describe tested workloads, not language coverage percentages.

Source compositions cover generic callbacks/results, nullable callbacks with
proven fallbacks, owning-record fields and temporaries, method captures, saved
callbacks, user function shadowing, ordinary fixed/dynamic arrays, and separate
input/callback factories updating the same counter. Evaluation traces distinguish
input preparation from callback preparation. Invalid programs include moved
receivers, void results used as values, wrong result/index types, owner captures,
unknown-null and mutable callbacks, wrong inputs/arity/type arguments, owner-valued
map results and unsupported implicit owner cloning.

## Ownership and allocation checks

Each emitted algorithm evaluates its input, callback and independent captures
once. Fold captures finish before the eager seed. Ownership checking follows
those full-expression boundaries: transient borrows used to construct independent
values end before the next stage, while stable owner-array input storage remains
borrowed throughout callback preparation and execution. Moved-state checking
preserves the emitted order, and enclosing unstaged expressions retain the
strongest nested owner use.

Ordinary value-array staging requires recursive copy proofs for input, result,
callback and captures, including constrained generic parameters. It cannot use
this rule to hide a lifetime-bearing `Ref`, owner-bearing container or
unconstrained type parameter. The associated rejection tests retain checks for
consumed factory arguments and mutation of held input roots.

The visitor allocator probe requires **zero algorithm allocations and releases**
for five-element, empty and singleton integer arrays, including captured callable
and scalar environments. Enclosing lifecycles must balance allocation/release
counts. The visitor uses O(1) workspace and exactly n callback calls. Payload
copies, particularly strings, and callback bodies retain their normal costs;
this is not a whole-program bounded-memory claim.

## Validation results

The standard-name integration batch passed all **six top-level groups** in
**394.869 seconds**, including a fresh full-frontend Kenbi gate and reuse of a
source-checked normal frontend snapshot. Map, fold, query and visitor matrices
each passed Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind:
**24,576 family/case combinations per working configuration** across the four
matrices. All three canonical KIR comparisons passed. The existing ordinary-array
callback inference matrix also passed 1,024 inputs × twelve families against
independent generic Go map/fold models.

The source composition, rejection, compiler-memory and allocation batch passed
all **four groups** in **460.466 seconds**. Twelve executable graphs passed
Clang O0/O2 UBSan, ASan/UBSan and full Valgrind; all thirteen invalid programs
were rejected. The compiler-memory group passed all **thirty input graphs** under
ASan/UBSan and full Valgrind, including unchanged output/diagnostics and intended
rejections (279.63 seconds including the instrumented frontend build). Allocation
accounting passed 128 lifecycles under Clang O0/O2 UBSan and GCC O2 UBSan, with
zero visitor allocations/releases and balanced enclosing cleanup.

The focused KIR regression passed in **152.308 seconds**, covering owning arrays,
string owners, owning borrow/record checks, native enum ordering and void-call
boundaries. Visitor native checks passed GCC O0/O2, Clang O2, ASan, UBSan and full
Valgrind. The final callback-staging unit batch passed in 0.037 seconds, including
the generic-scope/copy-proof cases. Source compiler, source CLI, CLI command and
coverage-report tests passed; the canonical report test batch took 19.502 seconds.
Production `go vet` passed for KIR, source compiler/CLI, CLI command and coverage
report packages.

Every C++ compilation is preceded by its Kenbi gate. Frontend gates require
file-wide ownership, bounds and initialization checks, static positive controls,
zero findings and zero unsafe vouches. They report **187 translation units / 601
function-name entries**. Legacy frontend `memoryFunctions`/`verified` counters are
zero; the affirmative per-unit scope metadata and controls establish which
analyses ran. Generated programs have separate gates. No safety vouch, finding
suppression, weakened diagnostic or deliberately crashing application test is
introduced.

The [CLI example](../../examples/owned-array-algorithms.kirsrc) passed its separate
Kenbi gate: 50 function-name entries, all three mandatory axes explicitly
file-wide, zero findings and zero unsafe vouches. Its legacy flow summary marks
four of five memory flows verified, with `push_back` as a trusted frontier;
this result does not claim a complete formal proof. It returned `42` under
Clang O2 ASan/UBSan, UBSan alone and an ordinary non-PIE build. Full Valgrind
reported **zero errors, 7 allocations/7 frees, zero bytes/blocks at exit**.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and supply **no leak-free evidence**. Working full Valgrind runs supply leak
checks; ASan uses `detect_leaks=0` independently of its other checks. These are
targeted results, not a claim that every repository test passed.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedAlgorithms|^TestCPPFrontendArrayCallbackInference$' \
  -count=1 -timeout=35m
```

Catalog denominators and closed goals remain unchanged: source plan 48
(2 complete, 46 partial), selected low-level correspondence 37 (6 complete,
22 partial, 9 pending), and managed correspondence 18 (all partial). This work
expands usable collection, ownership and callback operations within partial goals;
it does not imply full C++ syntax support.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
The checker was freshly built from the Kenbi working tree on base revision
`5fc5118e9807cbdc07c827263f252123b2e03fbc`, including its then-current updates.
The source/package fingerprint identifies that snapshot; the base revision alone
does not describe all tested checker changes. The checked runtime source/package
inventory still matched the sibling working tree when validation was recorded.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `7db69e0935c01a476a73dc2d0f065729f170c4cb9316dadb568f0602b68f7322` |
| Checker binary | `11f75d1fe74dae095acd90629c02270a28bd685b9699126e4b6510f9b2c46961` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Frontend source/header inventory (337 files) | `f47b01c5f8f93bb31a7f0c71e6159368af43d4940649729b7269dfa6c6c8d6c8` |
| Ordinary frontend binary | `8b4b499252574c7d8e22bf9592eae027997bad85c7ba1a08f59a961825d86af8` |
| Frontend build manifest | `f365e3b90972144ddadff133ed43e5230e8d4922f33a10df4001e381844ba974` |
| KIR production Go inventory (256 files, excluding tests) | `5152287eb7244fd9ee4c9ffe47e474963559b320060771ce7ccb59f8b4c12af3` |
| CLI binary | `2a0f7870a2473c6c62404ee2e46edf5146d460d3a1bdadb2c5b365d67cd565ba` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline. The
ordinary frontend snapshot manifest matched all 337 current source/header files.
Fingerprints identify tested artifacts; they do not establish checker soundness
or whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented frontend snapshots,
checker/dependency sources and binaries, Go/Nim caches and raw working logs were
removed after validation: 3,503 regular files, 468,332,901 logical bytes
(446.6 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example; no temporary binaries are
required to remain on disk.
