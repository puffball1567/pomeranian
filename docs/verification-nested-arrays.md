# Nested fixed-array verification

Date: 2026-09-10. Scope: direct checked Kinmokusei source to KIR to Go/C++,
plus explicitly trusted native C++ value-array calls from constructed KIR.
This is bounded semantic and memory-tool evidence, not whole-language support,
a proof of arbitrary external-library safety, or a speed/WCET measurement.

## Implemented behavior

Recursive arrays have bool or fixed-width signed/unsigned 8/16/32/64-bit leaves.
Multi-level reads, writes and integer updates retain each index's own type.
All index calls run once, outermost first, before bounds checks; writes also
evaluate the RHS before destination checks. Scalar leaf writes and whole-row
replacement modify the original binding. Intermediate read rows stay
references within the generated expression; the returned result is a value.
Ordinary copies, value parameters/results and range snapshots stay independent.

C++ emits nested `std::array`. Trusted nonthrowing native functions can accept
and return these values. Exact function-pointer typing rejects references,
wrong leaf widths, different dimensions, wrong result shapes and throwing
signatures. Native overloads are selected without implicit signature conversion.
This does not connect source `import cpp`, kenbi verification, C ABI array
layout, or Go-backend foreign-library adapters.

## Workloads and results

Toolchains: Go 1.23.5, GCC 11.4.0, Clang 14.0.0, Valgrind 3.18.1; Linux AMD64.

| Gate | Workload | Actual result |
| --- | --- | --- |
| `TestSourceBridgeNestedArrayDifferential` | 27 boundary + 64 seeded values (9815), across 116 selectors: **10,556 inputs + entry** | Handwritten Go = generated Go = C++ O0/O2; Valgrind, ASan and UBSan pass |
| Source composition | Eight integer widths × 13 updates, plus twelve paths | Copy isolation, array parameter/result mutation, row replacement, 3D updates, snapshot range under source mutation, bool equality, empty dimensions, for-post jumps, zero-filled elements, temporary-array reads and row copies |
| `TestSourceBridgeNestedArrayFailures` | Six dynamic failure paths | Handwritten/generated Go panic categories and C++ O0/O2 traps agree |
| `TestNestedArrayForeignDifferential` | 16 boundary + 64 seeded values (9907), six selectors: **480 inputs + entry** | Handwritten Go = separately linked C++; GCC O0/O2, Clang O2, Valgrind, ASan and UBSan pass; result, state, rolling trace and call count match |
| `TestNestedArrayFailureEvaluationOrder` | Read, assignment and compound update with invalid indices at every dimension of 2D/3D arrays: **15 cases** | Handwritten Go and C++ O0/O2 produce the same ordered events before panic/trap |
| `TestNestedArrayForeignHeaderContract` | Nine exact/mismatched declarations on GCC and Clang: **18 compilations** | Expected accepts/rejections pass; Go output still rejects missing C ABI integration |
| Validation and encoding | Eleven malformed write shapes; nine rejected source cases; nested zero-initialized KIR roundtrip | Pass; invalid paths cannot be encoded or emitted through either backend |
| Inner-index safety traversal | Hosted-allocation detection, scalar-loop restrictions, transitive foreign effects, ownership inference and use-after-consume rejection | Pass in dedicated unit tests; a later index cannot hide these operations from validation |
| Source standalone LSan | 10,556 inputs + entry | Pass; package 1.973 s |
| Foreign standalone LSan | 480 inputs + entry | Pass; package 3.586 s |
| Full direct-frontend regression | Thirteen matrices: **52,023 inputs + thirteen entries**, nineteen source failure paths, rejection and relocation checks | Pass; 75.837 s |
| Root regression, completed packages | Ownership / KIR / reporting / launcher | Pass; 44.593 / 162.326 / 32.400 / 0.007 s; added inner-index unit tests also pass separately |
| Initial full-root invocation | Legacy compiler plus the four packages above | Compiler reached the default 600-second suite timeout during native-safety tests; not counted as a completed compiler pass |
| Complete legacy-compiler rerun | `go test ./internal/compiler -count=1 -timeout 30m -v` | Pass; 538.012 s. Together with the four completed packages, all five root packages have successful regression results |
| Static analysis and checklist consistency | `go vet ./...`; backend/progress tests | Pass; generated progress document matches the fixed catalog |

Both standalone LSan runs first detected an intentional 32-byte leak with
exit 23, then completed the real workload successfully. The broad matrix
separates LSan with `GO_TO_NIM_SKIP_LSAN=1`; those skips are not counted as
passes. Compatible targeted LSan runs use non-PIE instrumented executables.
ASan uses `detect_leaks=0`; Valgrind and standalone LSan separately check leaks.
Deliberately trapped processes establish evaluation order, not leak freedom.

Arrays use automatic native value storage, without added reference counts,
heap-backed update frames or user release calls. Tool success and suite elapsed
times do not establish a performance advantage; required value-copy costs,
target stack bounds and maximum processing time remain separate work.

## Artifact identity

Digests cover encoded KIR and emitted C++ before appending the test driver.

| Workload | KIR SHA-256 | C++ SHA-256 |
| --- | --- | --- |
| Source nested arrays | `e52c266193de703a094b9ee033a109eae1167283b7ee78c4444bea251000d16e` | `14aeffba790398043de6aff2f0c77a0fdec2df27c8233dadfd8a381ccb506bcc` |
| Foreign nested arrays | `8d4913c7daf9432233e95ee43e8618842e24d846ab2dd7ed575750d8b025d907` | `23790d4bce3024879b45e89e8357888ce3639e84f1d8f64462d6cd216e06572a` |

The foreign KIR digest binds contract metadata, not external library bytes.
The exercised native library inputs additionally have these SHA-256 identities:

| File under `kir/testdata` | SHA-256 |
| --- | --- |
| `nested_arrays.hpp` | `44751bed10faf8546b092a99bb733e2cf2af10176072bd683ea94e538583b583` |
| `nested_arrays.cpp` | `dc7524fb67a69949839f7fac9de6c18bd7f429e1f955f9cd43b03479e11ec8d9` |
| `void_calls.hpp` | `bc85a16319a84e2475a9a75d5e4ba888be977adc4dfbe0556ae8a73ca37d8785` |
| `void_calls.cpp` | `0f98e4208a040b9d3d58a8c5dd80995be0b4faedb9690623664da7430d64485c` |

Fixtures, headers, libraries and independent oracles are retained under the
testdata directories. Temporary caches and executables are removed after
verification.

## Reproduction

From the project root, with the compatible checked frontend at `../onsentamago`:

```sh
GO_TO_NIM_SKIP_LSAN=1 go test ./kir -run '^TestNestedArray' -count=1 -v
GO_TO_NIM_SKIP_LSAN=1 go run ./tools/kinmokusei-bridge -frontend-root ../onsentamago -test -run Nested
GO_TO_NIM_SKIP_LSAN=0 go test ./kir -run '^TestNestedArrayForeignDifferential$/^LSan$' -count=1 -v
GO_TO_NIM_SKIP_LSAN=0 go run ./tools/kinmokusei-bridge -frontend-root ../onsentamago -test -run '^TestSourceBridgeNestedArrayDifferential$/^LSan$'
```

Run the last two commands in an environment allowing LSan's process inspection.
Required tools and all skips remain visible in verbose output.

## Remaining boundaries and progress

Owned/other non-scalar leaves, source zero declarations, arbitrary addressable
bases, C ABI layouts, checked-Go source array lowering and copy/stack budgets
remain outside this increment. General source imports are not connected.

The unchanged version-1 planned-capability checklist remains Go **2/44
complete (4.5%)**, **18/44 including partial (40.9%)**, and C++ **2/48 complete
(4.2%)**, **21/48 including partial (43.8%)**. Arrays and native foreign calls
remain partial; adding successful cases does not increase a whole-goal count.
