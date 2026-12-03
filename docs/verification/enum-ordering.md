# Native enum ordering verification

Date: 2026-11-08.

These are the ordering increment's historical inputs and source fingerprints.
Subsequent [native enum Map keys](enum-map-keys.md) extend the Map key profile;
the exclusions below describe this report's original scope.

This increment extends [native enum containers](enum-containers.md) with
default fixed/dynamic sorting, stable native-enum key projection and ordered
generic comparisons. The same constraint also admits enum values to the
existing `std/numeric` source functions. See the [language contract](../cpp-enum-ordering.md).
Native enum identity is retained, rather than erased to its underlying integer.

## Independent comparison corpus

Three project modules publish **16 aliases**: an enum and a record for each of
the eight signed/unsigned fixed integer widths. The record contains a native
enum key, an ordinal and an owning enum array. The graph also imports
`std/numeric` and the existing reviewed native effect fixture.

The main matrix contains **64 input pairs × 464 observations**. Each enum
family contributes **55 observations**:

- Five complete five-element results: default fixed sort, default dynamic sort,
  stable fixed key sort, stable dynamic key sort and explicit descending sort.
- Both complete original inputs, checking non-mutating behavior.
- All six comparisons through an ordered generic function, default arguments,
  generic forwarding through a symbolic function reference, a rest-loop minimum,
  normalized bounds, inclusive range
  and a contextually specialized function value.
- Empty fixed/dynamic and singleton sorting, native enum type defaults (both
  explicit enum defaults and earlier-parameter-dependent defaults), plus five observations of nested
  record/array copy independence after modifying a retrieved result.

The final **24 observations** check eager native inputs, cached keys and empty
inputs in fixed/dynamic forms. Twelve native calls per input occur across four
separately reset scenarios. Default-input traces must be **312 / 3 calls**;
three key extractions must produce **101 / 3 calls** and stable ordinals
**1, 0, 2**. Empty key sorts must leave those counters unchanged. The final
transport sentinel is excluded from the observation count.

The handwritten Go oracle uses distinct defined integer-backed enum types,
ordinary arrays and slices, direct typed comparisons, Go sorting and explicitly
cloned nested payloads. Stable key sorting uses `sort.SliceStable`. Native effect
results come from a separate Go counter model. It does not call KIR or parse
generated C++ to obtain expected results. These observations are not a grammar,
API-size-weighted, line-coverage or exhaustive-value percentage.

## Type admission and safety boundaries

The frontend shares one total-order value predicate across default and key
sorting. KIR uses the corresponding context-aware integer/bool/string/native
enum predicate. An enum gains `ordered` and `comparable`, but not `integer`,
`number`, signed/unsigned integer or floating operations. Floating default/key
sorting remains rejected; an ordered symbolic parameter alone does not prove
the total-order requirement because it may instantiate with a float.

The emitted C++ ordered concept adds only the native enum identities present in
the checked module. Eight-width KIR tests exercise a native enum reachable
through a generic call's type arguments, canonical encode/decode, header/type
guards, default fixed/dynamic sort and fixed/dynamic enum key signatures.
They retain rejection of arbitrary enum admission, retained Go emission,
non-total key types and numeric constraint use.

Native semantic guards still reject unscoped enums, wrong fixed representation
and unreviewed ADL comparison operators. No native enum or container identity
is published through a public library signature. The separate client uses
explicit uint16 C/C++ bounds APIs and a fixed uint64 ordinal result; private
enum identities remain out of both public headers.

Fourteen invalid source graphs reject floating defaults/keys, aggregate keys,
mixed enum identities, numeric constraint use, boolean ordered arguments,
nullable dynamic key callbacks, enum-valued comparator results and default
record ordering. Rejected programs must produce no native output and are never
executed. Compiler memory checks cover **15 module graphs**: the complete valid
graph and these fourteen frontend rejections.

The maintained older enum-container rejection corpus replaces its now-supported
plain-enum sorting rejection with unsupported default nested-array sorting.
Its count remains seventeen. Historical container verification describes the
original input set; it is not silently reinterpreted as a run of these new cases.

## Memory and verification policy

Native enum leaves introduce no allocator, descriptor, reference counter or
manual release operation. Default sorting copies the existing array; stable
key sorts reuse their existing automatic key/index buffers and copied values.
Nested vectors clean up through ordinary C++ RAII. No allocation/copy bound,
recoverable exhaustion, freestanding profile or runtime speedup is inferred.

Kenbi is built from the current CLI sources before native compilation. Static
positive controls must detect double-free, unchecked indices and uninitialized
reads without executing invalid programs. The full frontend gate covers
**164 translation units / 548 reported function-name entries**, with ownership,
bounds and initialization all `mode=file`, no findings and no unsafe vouches.
The reported zero modeled memory-function count is not an enumeration of all
compiler allocations or paths. Native fixtures and generated units have their
own required gates. The new predicate translation unit has explicit trailing
file-wide annotations.

ASan/UBSan and full Valgrind cover successful generated programs and compiler
accept/reject paths. Valgrind uses `--leak-check=full`, all leak kinds and error
exit 99. ASan's integrated leak checking is disabled; a separate LSan group is
credited only if its independent control works. Ptrace-incompatible LSan groups
skip without leak-free credit. No new concurrent native workload or native
TSan result is claimed. No intentional native crash path is added.

## Executed results

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on Linux
amd64. The final focused native/compiler batch passes **eight top-level groups**
in **797.897s**. There are no reported sanitizer or Valgrind errors in the
passing workloads.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| Eight-width 64 × 464 enum matrix | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 111.24s |
| Public example through source CLI, result 42 | O0/O2 + UBSan, ASan/UBSan, full Valgrind | 7.39s |
| Separate C++ and scalar C clients, 64 × 5 observations | O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.75s |
| Fourteen invalid sources | Normal rejection before native output | 0.79s |
| New compiler corpus, fifteen graphs | ASan/UBSan and full Valgrind | 268.12s |
| Existing numeric/string API group | Transport, 308 × 11-type Go matrix and twenty compiler inputs | 58.21s |
| Native enum representation/operator traits | Valid type accepted; wrong representation, unscoped type and ADL overload rejected by semantic inspection | 2.23s |

The new compiler group includes **232.25s** for the fresh instrumented frontend
build and ASan runs. All fifteen ASan/UBSan cases and fifteen full Valgrind cases
pass; the latter group takes **34.89s**. Elapsed groups include generation,
static checking and compilation as applicable; they are not application runtime
benchmarks. The maintained seventeen-case enum-container rejection group also
passes; its **204.18s** includes the first ordinary frontend build.

The existing numeric/string matrix passes in **23.19s**, comparing seven full
values and eight comparison flags for each of eleven types across 308 triples.
Its compiler subgroup passes **twenty** graphs in **34.87s**: five accepted and
fifteen normally rejected. These are additional regression inputs, not twenty
new enum features. It reuses the already built instrumented frontend in the
same test process. NaN payloads, signed zeros, strings, reversed bounds and
constraint failures retain their prior behavior.

Twenty-four distinct LSan groups in this final batch skip after the independent
control reports ptrace incompatibility. None receives leak-free credit. ASan's
integrated leak detection is disabled; full Valgrind supplies the active leak
checks. Native concurrency and TSan are not part of this increment.

KIR ordering/sorting checks pass in **0.037s** and their Go race run in
**1.304s**. Final progress/evidence/document-consistency tests pass in
**15.881s**; source compiler driver and source CLI checks pass in **0.046s**
and **0.014s**. Formatting and scoped Go vet pass for KIR, reporting and the
source drivers. The generated source, backend and correspondence reports are
regenerated from their catalogs.

Reproduce the final focused batch from the project root with a source-current
checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(EnumOrdering.*|EnumContainersRejections|NativeEnumsTraits|OrderedNumeric)$' \
  -count=1 -v -timeout=30m
```

## Integration findings and earlier regression evidence

The first integration run found the default-type copyability walker missing
native enum leaves. Resolving an earlier-parameter-dependent default to an enum
therefore failed before native emission. The walker now accepts native enum
values under its existing recursive policy. All eight matrix families exercise
explicit enum defaults and defaults derived from an earlier parameter.

An existing ordered-generic rejection case also expected a sufficiently
constrained `F<U>` function reference to fail. That operation is already part
of the [scoped reference profile](../cpp-symbolic-function-references.md): the
unchanged function-reference checker admits `parameter-ordered` copy proofs.
The earlier case uses no native enum or sorting operation. It is now an accepted
compiler input, and a separate comparable-to-ordered reference case must still
reject. The native matrix additionally executes symbolic references through
its generic forwarder on every enum family. No rejection gate is suppressed.

The initial broader run passed fixed default/key sorting and their rejection
groups, then the complete existing dynamic-sort group in **491.83s**, including
the twelve-family runtime matrix, stateful/contradictory comparisons, stable
keys, empty/run-boundary cases, modules, separate clients and all **23** compiler
memory inputs. Its frontend inventory was
`11e3d19e44981b58e41a538a0ecbb9b0f3a03025e9d5d45c9baea2c25bb25db3`,
before the enum-default walker correction. These are retained regression
results for that revision; the initial batch was **not an overall pass** and
is not represented as a whole-suite pass for the final fingerprint. The final
batch rebuilds and checks the corrected frontend and the new/default-related
corpora. Existing unrelated repository failures remain separately recorded.

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**, or
**48/48 with usable scope** and **2/48 (4.2%)** fully supported goals.
The selected low-level C++ correspondence remains **6 supported / 22 partial /
9 pending**, or **28/37 (75.7%)** with usable scope. All **18** selected managed
API families remain partial. Enum, array, generic and numeric-library scopes
expand without closing their full acceptance goals or changing denominators.

Version 2's goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
Enum Map keys, source enum declarations, public native enum/container ABI,
general operators/constraints, resource-bearing payloads and bounded native
container storage remain separate work. Existing unrelated
[full-suite limitations](native-scalars.md#full-suite-limitation) are not claimed
fixed by this focused batch.

## Source provenance

The checker base revision is
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Its current **21-file** Nim/nimble
CLI inventory, including working-tree contents, matches the copied sources
used to build the checker. The final ordinary frontend snapshot matches all
**294** current C++ source/header files, its compiler, flags and binary digest.
Instrumented frontend binaries are built separately after the fresh static gate.
Snapshots, checker binaries and build caches are temporary task artifacts.

Inventory fingerprints hash sorted project-relative paths and SHA256 values as
sorted, two-space JSON without a trailing newline. The KIR production inventory
contains `value_ordering.go`, `ordered_constraint.go`, `scalar_types.go`,
`array_sort.go`, `dynamic_sort_default.go`, `array_algorithms.go`,
`dynamic_algorithms.go` and `emit_cpp.go`, with `kir/`-relative paths prefixed in
the hashed records.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `3bdd759ed8e6df105efbb07591e0c6fb4c62bf5ef4f7f8835f06aaa2d394cae2` |
| Final frontend source inventory | `87cdf2bb5ae57edd4cb80963d441529e65453f30b9b2ae4b3f79605fb995e112` |
| Final ordinary frontend executable | `164d29e1f12baaaa881a9cdf44d48da44fa0b38bf10341523f5a480fdc2441fa` |
| Eight-file KIR production inventory | `01d8a91eb9b8fe2a2a3fedf85ace40f858991e554b0a362adb2ec89a03d0ee25` |
| frontend/cpp/value_ordering.cpp | `74bf0c1749995fcae97a170248b3eaea6b0114141fd0ee07ed993d112e269f23` |
| frontend/cpp/type_parameter_defaults.cpp | `151ba03a7cdd80fbeda653bdf6a988d9c54ef65b8c3a0630e1cfae9e46c6c338` |
| kir/ordered_constraint.go | `ccfe3710be7636909f76cedcdfbef62c5661d14170fb348a922a48dce3d5e4d2` |

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/binaries, Nim
cache, ordinary frontend snapshots, Go build cache, source manifests and
temporary logs were removed: **4,123 files / 427,612,948 logical bytes**. The
locator was also removed. Per-test compiler and generated-program directories
are cleaned by the harness, including on normal test rejection. No persistent
application or compiler cache is introduced.
