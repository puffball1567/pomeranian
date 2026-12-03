# Native enum Map key verification

Date: 2026-11-08.

This records the [scoped native enum key profile](../cpp-enum-map-keys.md).
Native enum keys retain their identity in C++ storage. Dedicated stateless
hash/equality functors use the enum's exact underlying integer, bypassing
enum-specific standard-library specializations. No allocator, descriptor,
reference counter, manual release operation or public native container ABI is
introduced.

## Corpus and independent model

Three project modules publish **24 aliases**: an enum, enum-keyed scalar Map
and enum-bearing record for each of eight signed/unsigned integer widths.
The record contains an enum key value, an owning string array and a nullable
capture-free enum callback. The existing reviewed native fixture supplies
separate ordered-effect calls.

The main matrix compares **64 input pairs × 456 observations**. Each enum
family contributes **56 observations**:

- 32 observations cover scalar tables: independently copied initial/updated
  states, checked lookup, replacement/deletion, sorted key snapshots,
  order-independent value sums, entries and entry constructors, bulk duplicate
  handling, length mismatch, merging and snapshot iteration while deleting
  entries from the source variable.
- Three observations cover enum-valued lookup and missing zero defaults.
- Five cover owning strings, embedded NUL bytes and missing empty strings.
- Eight cover copied records with enum fields, heap-backed string arrays and
  nullable callbacks, including missing-record defaults.
- Eight more cover callable lookup, nested enum-keyed Maps, owning arrays of
  such Maps and a constrained generic value-copy wrapper.

The final eight observations require native operand trace **123413 / 6 calls**,
with the intermediate construction trace **1234 / 4 calls**. Keys and values
evaluate once in source order. The transport sentinel is excluded from the
count. Iteration order is deliberately absent from expected output: comparisons
use association lookups, sorted keys, commutative integer sums and visit counts.
The mutation test has a two-entry guard against unbounded traversal regressions.

The handwritten Go oracle uses distinct integer-backed enum types, ordinary
maps/slices/records/functions, explicit storage clones and typed comparisons.
Narrowing input words can produce the same enum key; the model independently
requires the final associated value to win while earlier table copies retain
their values. These are duplicate logical keys after narrowing, not a claim
that distinct keys with equal native hash codes were exhaustively tested.
Boundary and raw-word pairs cover signed order, high unsigned words and unnamed
representable enum values. The Go model does not parse generated C++ or call
KIR to derive expected results.

## Framing and type checks

Primitive `map:<key>:<value>` encodings remain byte-for-byte unchanged. Enum
keys retain their existing canonical descriptor, whose JSON fields and qualified
symbols contain colons. The frontend consumes a flat quoted descriptor as one
key; KIR validates the canonical descriptor before recursively validating the
value with the original depth budget. The frontend's Map type/shape policy is
split into `map_types.cpp`; operation checking remains in `maps.cpp`.

Eight-width KIR checks cover canonical encode/decode, direct/nested/array and
callback storage, key-only header/representation guards, retained Go rejection,
hosted/public/foreign ABI boundaries, malformed descriptors/separators, unchanged
primitive encodings and excessive nesting. Floating, aggregate, callable,
symbolic, owner and reference key families remain rejected.

Fourteen source graphs reject integer/other-enum keys at typed operations,
incompatible merges/bulk results, floating/array/record/function/native-owner
keys, resource values, default Map sorting/equality and generic key parameters.
All reject before native output. The compiler memory corpus contains **15
graphs**: the complete valid graph and those fourteen frontend failures.
No rejected program is compiled or executed as an application.

Three separate library checks reject enum-keyed Map, array-of-Map and Map-valued
callback signatures. Four otherwise-unused type-only programs publish Map,
array, nested Map and callable aliases whose only enum occurrence is a key.
They preserve hosted/header/enum guards without importing native functions.
Semantic-only inspections accept the correct key type and reject wrong
representation, unscoped identity and ADL comparison overloads. Invalid native
types are never linked or executed.

The maintained older seventeen-case enum-container rejection corpus substitutes
a floating-key case for its now-supported enum-key case. The older reports
retain their historical scopes and fingerprints.

## Native policy and memory checks

The policy fixture declares `std::hash<Key>` and `std::equal_to<Key>` with
deleted constructors and call operators. Managed construction, copy,
replacement, lookup, membership and sorted key extraction still compile and
return 42 under Clang O0/O2, GCC, ASan/UBSan and full Valgrind. This checks that
neither hook is instantiated or invoked by the managed Map implementation.
Native keys remain enum typed; they are not erased to an integer table.

Current-source Kenbi gates run before native compilation. Static controls must
detect double-free, unchecked indexing and uninitialized use without executing
invalid examples. The full frontend gate covers **165 translation units / 549
reported function-name entries**, with ownership, bounds and initialization all
`mode=file`, no findings and no unsafe vouches. Its zero modeled memory-function
count is not an enumeration of compiler allocations or proof of all paths.
Fixtures and generated units receive their own required gates. The new type
policy file and generated integration units use explicit trailing file-wide
markers.

Nodes, strings, vectors, records and snapshots retain automatic C++ RAII cleanup.
The corpus contains heap-backed strings and copied/replaced nested payloads;
Valgrind checks actual allocations rather than inferred native owner counters.
There are no new custom-owner allocation counters, failure-injection claims,
bounded-allocation guarantees or runtime speedup claims.

## Executed results

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on Linux
amd64. The final focused batch passes **13 top-level groups** in **545.171s**.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| Eight-width 64 × 456 matrix | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 143.04s |
| Public example through source CLI, result 42 | O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.59s |
| Deleted native hooks, result 42 | O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 9.88s |
| Four key-only programs, result 42 | O2 + UBSan, ASan/UBSan, full Valgrind | 16.44s |
| Separate C++/C clients, 64 × 7 observations | O0/O2 + UBSan, ASan/UBSan, full Valgrind | 10.36s |
| Correct/invalid key representation and comparison traits | Semantic inspection only | 3.45s |
| Fourteen invalid source graphs | Normal frontend rejection without native output | 0.89s |
| Three public signature boundaries | Rejection before public ABI output | 0.01s |
| Compiler, fifteen graphs | ASan/UBSan and full Valgrind | 240.58s |

All **15 ASan/UBSan** and **15 Valgrind** compiler cases pass. The compiler group
includes **214.09s** for the fresh instrumented frontend build and ASan runs;
its Valgrind group takes **25.38s**. Group timings include generation, static
checking and compilation as applicable; they are not application runtime
benchmarks. The scalar C client and fixed-word C++ client keep native enum and
private hash/equality types out of both public headers.

The existing primitive Map comparison passes **566 inputs × seven results**
under Clang O0/O2 and GCC with UBSan in **10.53s**; ASan/UBSan and full Valgrind
pass in **9.55s**. Existing primitive Map rejections and the maintained
seventeen-case enum-container rejections also pass. This does not claim that
every historical Map test or the complete repository suite was rerun.

Full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99` with no reported error. ASan
halts on errors and disables its integrated leak detector. Four distinct LSan
groups in the final batch skip after an independent control reports ptrace
incompatibility; none receives leak-free credit. No concurrent native workload
or native TSan result is introduced.

Focused KIR checks pass in **1.336s**, their Go race run in **12.056s**,
progress/evidence/document-consistency checks in **16.563s**, source compiler
driver checks in **0.113s** and source CLI checks in **0.018s**. Formatting and
scoped Go vet pass for KIR, reporting and the source drivers. The earlier
standalone enum-key matrix also passes all active modes; it is not additional
unique coverage or another feature count.

Reproduce the final focused batch from the project root with a source-current
checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(EnumMapKeys.*|EnumContainersRejections|Maps(Differential|NativeMemory|Rejections))$' \
  -count=1 -v -timeout=30m
```

This run uses only a temporary, source/compiler/flags/binary-matched ordinary
frontend snapshot after a fresh whole-frontend Kenbi gate. Omit explicit
snapshot selection to build an ordinary frontend from source. Instrumented
frontend binaries never reuse the ordinary snapshot.

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**, or
**48/48 with usable scope** and **2/48 (4.2%)** fully supported goals. The
selected low-level correspondence remains **6 supported / 22 partial / 9
pending**, or **28/37 (75.7%)** with usable scope. All **18** managed API families
remain partial. Enum and Map/array scopes expand without closing their full
acceptance contracts or changing denominators.

The version-2 correspondence goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These are different capability inventories, not a combined language completion
or API-size-weighted coverage percentage. Source enum declarations, general key
types, foreign STL marshalling, public native enum/container ABI and bounded
storage remain separate work. Existing unrelated
[full-suite limitations](native-scalars.md#full-suite-limitation) are not claimed
fixed by this focused verification.

## Source provenance

Checker base revision:
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Its current 21-file Nim/nimble CLI
inventory, including working-tree contents, matches the copied source-built
checker. The ordinary frontend snapshot matches all **295** current C++
source/header files, compiler, flags and binary digest.

Inventory fingerprints hash sorted project-relative paths and SHA256 values as
sorted, two-space JSON without a trailing newline. The five-file KIR production
inventory contains `kir/map_key.go`, `kir/map.go`,
`kir/dynamic_array_elements.go`, `kir/map_emit.go` and
`kir/emit_cpp_expression.go`.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `53745ef113f5ae182236de2542762edf9ef60aecb5ee56c935410f7ba3a31415` |
| Frontend source inventory | `6bf4ea814a3bb956647a06aa8b68c44c7724828244f77098602f1b43da688a06` |
| Ordinary frontend executable | `f66afbb284dc22250f0ad150df897ae3e193d27723b692ea9495655db5e12d77` |
| Five-file KIR production inventory | `602e4d7196d31f9b51fcef512890a2f1976d7a8e838392ded5dddb578599eb32` |

## Temporary artifact cleanup

After all test processes completed, the task-owned checker source/binary, Nim
cache, ordinary frontend snapshot, Go build cache, source manifests and
temporary logs were removed: **4,080 files / 376,408,622 logical bytes**. The
locator was also removed. Per-test compiler and generated-program directories
are cleaned by the harness. No persistent application/compiler cache is added.
