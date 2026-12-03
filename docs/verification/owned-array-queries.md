# Short-circuit owner-array query verification

Run date: 2026-11-12. [API contracts](../cpp-owned-arrays.md#short-circuit-owner-queries).

This workload covers `arrayBoxFindIndex`, `arrayBoxFindLastIndex`,
`arrayBoxSome` and `arrayBoxEvery`, from TS-like source through KIR validation
and ownership inference to native C++. Predicates receive independent payloads;
the array is read-only borrowed. Algorithms stop at the decisive element and
preserve existing owner identities, payloads, order and vector capacity.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayQueries` | 512 rows × twelve payload families = 6,144 cases; twelve query results and five unchanged payload observations per case |
| `TestCPPFrontendOwnedArrayQueryShapes` | Nine executable graphs: eight source compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayQueryRejections` | Eleven invalid programs: one downstream ownership violation and ten frontend callback/type/capture violations |
| `TestCPPFrontendOwnedArrayQueryAllocations` | 128 counted lifecycles; exact forward/reverse short-circuit traces, empty/singleton cases and allocation/release balance |
| `TestCPPFrontendOwnedArrayQueryCompilerMemory` | 22 graphs: eleven valid programs, one downstream ownership rejection and ten frontend rejections |
| `TestOwnedArrayQueryNativeSafety` | Sizes 0..65, indexed and non-indexed predicates, direct Box identity/order/capacity checks through const native references |

The handwritten Go oracle uses ordinary independent payload values and scans
all input indices to calculate first/last matches, existential and universal
results. It does not model generated early exits. Payload equality follows the
explicit source predicate: floats retain ordinary NaN inequality rather than
inventing a total ordering. Numeric extremes, booleans, binary32/64 values and
owning strings participate. The generated source also combines value equality
with original-index range predicates, including signed minimum and maximum
thresholds, duplicate values, absent matches and lengths zero through five.

Each case executes four indexed queries, four value-only queries, and four
constant-predicate queries. Per native configuration this gives **73,728 query
results and 30,720 unchanged-payload observations**. Empty `some` is false;
empty `every` is true; absent first/last searches return `-1`. These are workload
counts, not language completion percentages.

Source compositions cover inferred generic and overloaded predicates, copyable
method receivers, read-only forwarding through owning records, temporary record
fields, nullable callbacks with proven fallbacks, long string captures with
NUL/UTF-8, and queries before/after stable sorting. Rejections cover moved
receivers, null callbacks, result/payload/index/arity mismatches, owner/receiver
captures, copyable arrays and extra type arguments. Const receivers are valid.
Capturing predicates are supplied directly to query builtins; transporting
capturing closures through ordinary function parameters remains outside this
extension. Read-only array forwarding and independent value arguments remain
supported.

## Ownership, short-circuit and allocation evidence

The native KIR workload records Box observation identities before queries and
compares each position afterward. Both indexed and non-indexed paths operate
through a const reference, over every input size from zero through 65.
No predicate can receive an element owner or reference into vector storage.
Independent const captures use the existing synchronous callback contracts.

The separate allocator probe covers 128 complete lifecycles with a five-element
array, seven match positions (including absent matches), plus empty and singleton
arrays. Its native predicate checks payload/index agreement and records the
exact visit count and decimal index trace. First-index and `some` stop at the
first true result; `every` stops at the first false result. Last-index scans in
reverse and stops at the last matching original index. Empty input invokes no
predicate, and singleton inputs invoke it once per query.

Scalar queries add **zero allocations and zero releases**, preserve capacity
and stored values, and balance total enclosing-scope allocation/release counts.
They use O(1) algorithm workspace and at most n visits. Reverse traversal checks
for a nonzero cursor before decrementing. Callback/capture staging occurs once
in source order even for an empty input. Owning payload snapshots, capture
copies and callback bodies retain their ordinary allocation/work costs.

## Results

The corrected 6,144-case differential matrix passed Clang O0/O2, GCC,
ASan/UBSan and full Valgrind. The final invocation took 173.911 seconds,
including its fresh complete frontend gate; the matrix group took 47.03
seconds. All 73,728 query results and 30,720 payload observations per native
configuration matched the independent Go reference.

The accompanying integration run passed its other five groups: owner payload
callbacks (42.13 seconds), query allocation accounting (4.39), query source
shapes (65.46), query rejections (0.04), and the existing owner stable-sort
matrix (162.13). The combined invocation initially reported failure because
the query harness used a payload-bit writer that printed signed `-1` as an
unsigned integer. The harness now prints query results as signed integers;
payload bit transport is unchanged. Only that matrix required the corrected
rerun; the other five groups passed without production changes. This is not
a claim that the initial combined invocation exited successfully.

All 22 compiler input graphs passed under ASan/UBSan and full Valgrind
(456.441 seconds including its frontend gate; the compiler-memory group took
326.55 seconds). The full frontend gates required positive controls and
reported **186 translation units / 600 function-name entries**, with ownership,
bounds and initialization explicitly file-wide, zero findings and zero unsafe
vouches. Legacy `memoryFunctions`/`verified` counters were zero; affirmative
scope metadata and static controls establish which analyses ran. Generated
programs passed separate gates before native compilation.

The focused KIR regression passed in 111.641 seconds, covering owning arrays,
string owners, owning borrow/record checks and native enum ordering guards.
The new query-native workload passed GCC O0/O2, Clang O2, ASan, UBSan and
full Valgrind. Source compiler, source CLI, CLI command and coverage-report
tests passed, together with production `go vet` for KIR, coverage-report,
source compiler and source CLI packages.

The [CLI example](../../examples/owned-array-queries.kirsrc) passed its separate
Kenbi gate with 37 function-name entries, ownership/bounds/initialization
explicitly file-wide, zero findings and zero unsafe vouches. Its legacy flow
summary marked four of five memory flows verified and listed `push_back` as a
trusted frontier; these results do not claim a complete formal proof. The
example returned `42` without diagnostics under Clang O2 ASan/UBSan, UBSan alone
and an ordinary non-PIE build. Full Valgrind reported **zero errors,
6 allocations/6 frees and zero bytes/blocks remaining at exit**.

The initial differential fixture attempted to transport a capturing closure
through an ordinary function argument, which the existing callback rules
correctly rejected before native compilation. The corrected helper receives
independent values and constructs its synchronous predicate at the builtin
call. The independent Go expectations and production capture rules were
unchanged.

LSan positive controls reported an unsupported ptrace environment. Those cases
were skipped and provide **no leak-free evidence**. Working full Valgrind runs
supply the leak checks; ASan uses `detect_leaks=0` independently of its other
checks. These are targeted results, not a claim that every repository test
passed. The separate [known returning-branch checker report](kenbi-returning-branch.md)
remains outside this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayQuer|^TestCPPFrontendOwnedArraySort$|^TestCPPFrontendOwnedArrayCallbacks$' \
  -count=1 -timeout=35m
```

The full frontend Kenbi gate runs before C++ compilation, requiring file-wide
ownership, bounds and initialization analyses plus static positive controls.
Generated programs pass separate gates before native compilation. No safety
vouch, finding suppression, weakened diagnostic flag or deliberate application
crash is introduced.

Catalog denominators and closed goals remain unchanged: the source plan has
48 goals (2 complete, 46 partial); selected low-level correspondence has 37
(6 complete, 22 partial, 9 pending); managed correspondence has 18 (all partial).
These APIs expand existing partial collection/ownership/callback goals.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
A fresh release checker was built from Kenbi revision
`5fc5118e9807cbdc07c827263f252123b2e03fbc` with `checksums` 0.2.2.
The checker source/package inventory was compared with the checkout again
after validation and remained unchanged.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `d553d4704fedf66e805afd62e21bef6d73fecc3d8ae0de3dfacf64e2352a0f8f` |
| Checker binary | `fa03617a39cdf00632a38df8ab2dc240744f8f37cc78ce7657d9f7003873c30e` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Frontend source/header inventory (335 files) | `4243b4c7eabea89c11edb564804d6980fb58dbd32e9e971b2f5ae6327b2d4ee7` |
| Ordinary frontend binary | `4e52b3ed1d7e4baaf4ba2166947e865c864b82288ce7911161389adaac4a82ed` |
| Frontend build manifest | `3a92328255b51238aa0d9d27dffcf2c1a0133b2a3702e8f3f11eeea4c5d78868` |
| KIR production Go inventory (250 files, excluding tests) | `7f3cdbcfb8bc4436befdca184ac26b09e843c37611ec8b11ac03db9bfd3b5ae7` |
| CLI binary | `4f7b887e1606181f57c4df611b5d6ae336b2b9e949d3579a5c47f0169d6ce074` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline.
The ordinary frontend snapshot manifest was checked against all 335 current
source/header files. Fingerprints identify tested artifacts; they do not
establish checker soundness or whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented compilers, checker and
source snapshots, dependency sources, Go/Nim caches and raw working logs were
removed after recording results: 3,297 regular files, 355,705,879 logical bytes
(339.2 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example, without retained temporary
binaries.
