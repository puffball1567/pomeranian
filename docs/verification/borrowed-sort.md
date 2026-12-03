# Borrowed comparator and key-sort verification

Run date: 2026-11-18 (JST).
[Language and KIR contract](../cpp-borrowed-sort.md).

## Executed behavior

Borrowed callback transport now covers both `toSorted(compare)` and
`toSortedBy(key)` for copy-value fixed and dynamic arrays. The common transport
therefore reaches **17 algorithm families**, up from fifteen non-sorting
families. This count describes that specific callback profile, not the language
or C++ standard library as a whole.

Comparators retain the bounded bottom-up merge schedule. Stateful and
contradictory comparators never enter `std::sort`; each comparison consumes an
index. Key callbacks execute once per element in original-index order; only
cached total-order keys enter sorting. Receiver environments use stable NoConsume
parameters and reference wrappers rather than owner-bearing function values.

The handwritten generic Go oracle merges independent value runs, rather than
mirroring the C++ emitter's index-buffer representation. Its key-sort oracle
precomputes keys, then uses Go's stable sort without further callback invocation.
Pointer-held closure state independently models the retained receiver's trace
and counter. Comparisons check all output elements and metadata rather than a
single checksum.

| Workload | Observations per working native mode |
| --- | ---: |
| Typed payload, permutation, source-preservation and state matrix | 1,550 × 12 payload types × 58 values = **1,078,800 values** |
| Signed comparator widths and total-order key types | 578 seed/length observations, **310,562 values** |
| Total new exact comparisons | **1,389,362 values** |

All values match in **Clang O0, Clang O2, GCC, ASan/UBSan and full Valgrind**.
The ordinary Clang/GCC comparison modes also use UBSan. LSan's runtime control
reports ptrace incompatibility; its skipped variants provide no leak evidence.
Full Valgrind supplies the working leak check.

The typed matrix covers bool, eight fixed-width integers, float32, float64 and
strings. Float payloads compare complete bits, including NaNs and signed zeros;
strings compare every byte, including NUL and multibyte text. Each evaluation
returns thirty payloads, twenty element IDs and eight receiver count/trace
values. The thirty payloads include both unchanged source arrays. Consistent,
always-left, always-right and contradictory/stateful comparison modes are
observable. Fixed/direct and dynamic/local-wrapper paths retain separate state.
Immutable scalar captures accompany the borrowed environments.

The 1,550 observations comprise thirteen boundary seeds, 1,025 consecutive seeds
and 512 deterministic random seeds; values may repeat. These are observations,
not an exhaustive or distinct-input count.

The width matrix covers int8/int16/int32/int64 comparator results with extreme
negative/positive values, all eight integer key types, boolean keys and owning
string keys. Thirty-two seeds are crossed with eighteen lengths at empty,
singleton and merge-run boundaries through 129; two additional rows exercise
4,096 and 4,097 dynamic elements. It checks complete permutations and receiver
state, including exactly-once indexed keys. This is not an allocator-exhaustion,
stack-exhaustion or intentional crash workload.

## Lifetime, allocations and compiler checks

Static source contracts require **48 direct borrowed sort operations / 48 mutable
NoConsume receiver positions / 24 indexed cached-key operations** in the typed
matrix. No retained receiver escapes as a function reference. KIR tests cover
canonical transport, executable symbol rewriting, private-target library
emission and public-header isolation. This does not claim an additional native
separate-object library client was executed.

Ten source compositions return `42` in all five working modes. They cover saved
methods, direct readonly/mutable methods, multiple receivers and immutable value
captures, closed generic comparator/key methods, completed input-method borrows,
nested algorithms, empty arrays and singletons. Eight invalid programs reject
unsigned comparators, floating keys, comparator index parameters, owner use after
binding, readonly receiver mutation, temporary direct receivers, runtime-selected
borrowed targets and receiver consumption. Invalid programs are never executed.
Older borrowed-callback rejection cases now check unsigned comparator results
rather than rejecting sorting merely because it carries a borrowed environment.
Those suites continue to reject actual contract violations.

The fixed-array allocation probe executes **1,024 evaluations × 32 comparator/key
sort pairs = 65,536 logical sorts** and compares 4,096 values with handwritten Go
checksum **11818111189863154201**. Clang O0/O2, GCC and ASan/UBSan permit at most
one payload allocation and one additional simultaneously live payload per
evaluation, with balanced releases. Compiler elision is allowed. Valgrind
independently checks the checksum workload with counter assertions disabled.
No per-sort heap closure or receiver clone is introduced. This measures
allocation growth; dynamic buffers, string keys, payload copies and user callback
work retain their ordinary costs. It is not a runtime-speed benchmark.

The compiler memory workload contains **21 graphs**: three typed/width/allocation
programs, ten compositions and eight invalid programs. Independently built
ASan/UBSan and full Valgrind runs reproduce ordinary frontend output byte for
byte, including frontend rejection diagnostics. Ownership failures that pass
raw frontend transport are separately rejected by KIR in the driver tests.
ASan uses non-PIE, DWARF4, `detect_leaks=0` and fatal sanitizer findings. Valgrind
uses full leak checking, all leak kinds and error exit 99.

The published CLI example returns `42` in all five working modes. A separate
unsuppressed Valgrind run records:

```text
in use at exit: 0 bytes in 0 blocks
total heap usage: 2 allocs, 2 frees, 76,800 bytes allocated
ERROR SUMMARY: 0 errors from 0 contexts (suppressed: 0 from 0)
```

These process totals include runtime/I/O allocations; they are not a
sort-only allocation count.

## Kenbi, provenance and regression selection

A current-source Kenbi 0.1.3 release build checks C++ before compilation.
This snapshot builds without local source repairs. Static-only double-free,
unchecked-index and uninitialized-read controls detect their defects. All
**205 implementation translation units / 645 reported function-name entries**
have file-wide ownership, bounds and initialization, no unchecked names,
no findings and no unsafe vouches. Implementation `memoryFunctions=0` and
`verified=0` are recorded as modeled-operation counters; they do not count all
implementation functions or memory accesses.

Generated programs are also checked before native compilation. The separately
recorded CLI example reports **35 function-name entries / 8 modeled memory
functions / 8 verified**, with file-wide mandatory axes and no findings or
unsafe vouches. That eight-function denominator belongs to the example, not to
the compiler implementation.

Digest convention: sort relative names, then hash each UTF-8 name, NUL, complete
file bytes and NUL with SHA-256. Frontend inventory includes `.cpp` and `.hpp`;
KIR inventory includes production `.go`. The captured checker source and package
manifest exclude the separately captured dependency.

| Inventory | Files | SHA-256 |
| --- | ---: | --- |
| C++ frontend | 373 | `0905c2e6caa08abe2d229021049c3ad70b7dcde72508cdc7653dceea564007b9` |
| KIR production Go | 292 | `82a2b0d5a80a4ad517d8ae66a22993e8fc29c4613031b50949a107c5bdfdc73e` |
| Unmodified Kenbi snapshot | 22 | `8c4d55522e8c238a5a9dc656bde9eec0a16cf540b68ad7e5ad54332e3186e4e7` |
| checksums dependency source | 7 | `a08cb0c33189f635f642999fcae974fd20b8bd437b4ee8ec15919c71926d5804` |

Kenbi was built with Nim 2.2.10 and `-d:release`. Checker binary SHA-256:
`b6091fac727f81b402e178ed9d3d72fcb9132bc05dbfdc048c7cf21e3bcf9437`.
Toolchain: Clang 14.0.0, GCC 11.4.0, Go 1.26.10 linux/amd64 and Valgrind 3.18.1.
The ordinary frontend uses C++20, `-Wall -Wextra -Werror -O1 -gdwarf-4`.
Its binary SHA-256 is
`dfed748c1eafcf64a9f61a8a2ed904cd565d09e8693c41699a66f8e7809f5660`;
the compiler binary SHA-256 is
`31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589`.
Ordinary reuse verifies sources, compiler, flags and binary hashes;
instrumented builds are independent. CMake configured with Clang and includes
all 205 implementation units exactly once. This checks manifest/configuration
parity, not a separate full CMake release build.

All **nine new source groups / 21 selected source and regression groups** pass
in the completed native batch. All **146 selected KIR groups** pass, along with
the coverage-report, sourcecompiler, sourcecli and Hakuryu CLI packages and
selected five-package `go vet` checks. This is a selected verification result,
not an unfiltered repository-wide regression claim. Retained cases cover
ordinary comparator/key sorts, previous borrowed array transport and rejection
of unsupported owner/callable behavior.

From the project root, with a current-source release-built checker:

```sh
KIR_KENBI=<release-built-kenbi> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendBorrowedSort' -timeout=40m -count=1 -v
```

The explicit package budget accommodates independent instrumented builds and
several native workloads. Individual Kenbi, compilation and native execution
deadlines remain enabled. Use a task-local `TMPDIR` and `GOCACHE`, then remove
them after recording results.

Planning denominators remain unchanged: source **2 complete / 46 partial /
0 pending of 48**; low-level correspondence **6 complete / 22 partial /
9 pending of 37**; managed APIs **0 complete / 18 partial / 0 pending of 18**.
This extends executable scope inside partial goals. Seventeen borrowed algorithm
families are not general C++ grammar coverage or escaping-closure support.

The task-local verification tree, including checker copies, binaries, CMake
output, logs and Go/Nim caches, was deleted after recording results. Allocated
blocks were counted once per `(device, inode)` with `st_blocks × 512`:
**374,259,712 bytes (356.92 MiB)** across 3,603 unique entries
were removed. No unrelated temporary files were deleted.
