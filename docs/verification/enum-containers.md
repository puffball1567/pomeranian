# Native enum container verification

Date: 2026-11-08.

This records the original container increment. Subsequent [enum ordering](enum-ordering.md)
extends its sorting/generic profile. The maintained rejection corpus now uses
an unordered nested-array case in place of the former plain-enum sorting rejection;
the historical results below describe the original input set.
[Enum Map keys](enum-map-keys.md) subsequently replace the former enum-key
rejection with a floating-key rejection in the maintained seventeen-case corpus.

This increment admits a scoped native enum as a copyable leaf in hosted
`Array<T>` elements and `Map<K,V>` values. The frontend and KIR share the
existing recursive storage rules; no allocator, reference counter, manual-free
operation, KIR opcode or public ABI representation is introduced. See the
[contract and example](../cpp-enum-containers.md).

## Corpus and independent model

The main graph has **three modules and 32 published aliases**: an enum,
dynamic-array, Map-value and nested record alias for each of the eight fixed
signed/unsigned integer widths. Enum members and native calls come from the
existing reviewed Clang-discovered enum fixture. Canonical KIR encode/decode
round-trips precede native emission.

Sixty-four boundary/raw-word pairs produce **520 observations per input**:
64 observations for each of eight enum families, then eight ordered native
effect observations. The final transport sentinel is excluded from the count.
The independently handwritten Go model uses distinct integer-backed enum types,
ordinary slices, maps, records, fixed arrays and functions. It explicitly clones
slice/map storage instead of inheriting Go's assignment aliasing semantics.

The cases exercise:

- Literals, generic copy wrappers, append, checked updates, clipped slices,
  reversal, concatenation and equality search.
- Negative and maximum-unsigned reads, invalid writes and zero enum defaults.
- Array iteration while replacing elements and appending to the original
  variable, checking the independent traversal snapshot. A four-element guard
  bounds the test even if snapshot isolation regresses.
- Embedded-NUL string keys, Map copies, missing lookups, replacement/deletion,
  key/value/entry snapshots, entry round-trips, duplicate-key bulk construction,
  length-mismatch failure and merging. Unspecified Map iteration order is
  excluded from observations; values are compared by lookup or order-free sum.
- Retrieved nested records, fixed/dynamic arrays, Maps of enum arrays,
  arrays of enum arrays and nullable enum callbacks, including independent
  mutation and missing-record defaults.
- Five native calls whose trace must be **12345** and call count **5**.

The corpus counts observable values, not allocation events, C++ grammar
coverage, code-line coverage or arbitrary-module compatibility. It contains no
native owner allocation counters and makes no measured speedup claim.

## Rejection and compiler paths

Seventeen source cases reject different enum identities/representations,
integer values in enum arrays, enum Map keys, owner/Box/reference/shared or
resource-callback elements, default enum sorting, searching non-comparable
records, wrong Map key types and enum-valued indices. All must fail before
native output; rejected programs are never compiled or executed.

Three separate public-library checks reject enum array, Map and record
signatures. Scalar C exports and supported fixed-value C++ exports may use
these containers privately. Four unused-signature programs retain enum/header
guards and hosted requirements for arrays, Maps, nested containers and
container-valued callbacks without importing native functions.

Compiler memory checks cover **18 module graphs**: the valid graph and all 17
frontend rejections. Each graph is checked under the instrumented C++ frontend
and full Valgrind, including import and rejection cleanup. These counts are
graphs, not 18 new language features. KIR unit checks cover all eight enum
representations, recursive copy proofs, canonical transport, otherwise-unused
enum/header guards and rejection of non-hosted, retained Go, public/foreign ABI,
excessive nesting and capability-bearing shapes.

## Static gate and reverse-search correction

The source-built Kenbi is checked against the current 21-file Nim/nimble CLI
inventory. Before native compilation, static controls must detect double-free,
unchecked indexing and uninitialized use. The complete frontend gate covers
**163 translation units / 547 reported function-name entries**, with ownership,
bounds and initialization all `mode=file`, no findings and no unsafe vouches.
Its zero modeled memory-function count is not a count of compiler allocations
or proof that every program path is modeled. Fixtures and generated units also
pass their required Kenbi gates before C++ compilation.

The first native batch stopped this new corpus at a generated reverse-search
`UNVALIDATED_INDEX` finding; no successful native result is credited to that
attempt. A correctly configured minimal example reproduced a safe guarded
access being rejected; [the reduced report](kenbi-reverse-search.md) records
the exact code, checker scope and safety reasoning. Reverse search now uses
standard C++ reverse iterators and `std::find`, with no suppression or unsafe
vouch. The isolated replacement passes all three file-wide axes. Existing
1,024-row × 12-family collection comparisons exercise empty arrays, missing
matches and signed starting-position boundaries after this general change.

## Executed checks

The toolchain is Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Native modes compare the complete expected output, including
ordinary failure values and ordered effects.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 64 × 520 enum container matrix | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 114.61s |
| Separate C++ and scalar C library/client | O0/O2 + UBSan, ASan/UBSan, full Valgrind | 99.84s |
| Binding/source CLI, result 42 | O2 + UBSan, ASan/UBSan, full Valgrind | 79.31s |
| Four type-only programs, result 42 | O2 + UBSan, ASan/UBSan, full Valgrind | 17.81s |
| Repository example, result 42 | O2 + UBSan, ASan/UBSan, full Valgrind | 5.84s |
| 17 invalid source cases | Rejection before native output | 0.72s |
| Three public signature boundaries | Rejection before public ABI output | 0.75s |
| Compiler, 18 module graphs | ASan/UBSan and full Valgrind | 218.00s |

The compiler group includes **188.68s** for the fresh instrumented frontend
build and ASan runs; its full Valgrind group takes **28.43s**. Timings include
generation, compilation, static gates and execution as applicable; they are not
application runtime benchmarks. The library client evaluates each input through
both scalar C and fixed-value C++ exports, keeping enum/container types out of
the public headers.

Full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99` and reports no error for these
workloads. ASan/UBSan stops on an error; ASan's integrated leak detection is
disabled, so its pass is not credited as an LSan result. The separate LSan
positive control fails under ptrace in this environment; corresponding groups
skip with **no leak-free credit**. No concurrent native workload or native
TSan result is claimed.

Focused KIR transport/type/collection checks pass in **0.417s**, with the
selected enum/collection race checks passing in **3.497s**. Progress/evidence
tests pass in **16.333s**, the importer in **38.581s**, source compiler driver in
**0.035s**, and source CLI in **0.012s**. Formatting and scoped Go vet pass for
KIR, reporting, the importer and source drivers. Existing collection module,
library and 1,024-row × 12-family runtime comparisons also pass under their
active native modes. This is focused regression evidence, not a whole-repository
test-suite pass.

The final focused native/compiler batch passes **12 top-level groups** in
**904.452s**. The existing owning-Map regression passes in **218.15s**, including
512 input pairs × 12 value families, key snapshots, ordered effects,
dependencies and rejections. Its older compiler-memory subgroup is omitted;
the new 18-graph compiler corpus is run in full. All **18 ASan/UBSan** and
**18 Valgrind** compiler cases pass. Ten distinct LSan groups in this final
batch skip after the independent control's ptrace diagnostic, without leak-free
credit. The initial failing batch is not counted as another successful run.

With a source-current checker, the focused batch is reproducible from the
project root:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(EnumContainers.*|DynamicCollections(Differential|Modules|Library)|MapValues)$' \
  -skip '^TestCPPFrontendMapValues/CompilerMemory$' -count=1 -v -timeout=35m
```

This command builds an ordinary frontend unless an explicitly selected,
source/compiler/flags/binary-matched temporary snapshot is supplied. Fresh
Kenbi gates still run; instrumented frontend binaries never reuse that ordinary
snapshot.

## Progress accounting

This expands usable cases within existing partial enum, dynamic-array and Map
goals. It does not close their full acceptance contracts or alter a denominator.
The source checklist remains **2 supported / 46 partial / 0 pending**, first-use
reach **48/48** and fully supported goal rate **2/48 (4.2%)**.
The selected version-2 C++ correspondence remains **6 supported / 22 partial /
9 pending**, first-use reach **28/37 (75.7%)**. All **18** selected managed API
families remain partial. These inventories measure different goals and neither
is a whole-language completion percentage.

The correspondence goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
Map enum keys, default enum ordering, source enum declarations, public native
enum/container ABI, bounded/freestanding storage, recoverable exhaustion and
resource-bearing container payloads remain separate work. Existing unrelated
[full-suite limitations](native-scalars.md#full-suite-limitation) are not
reclassified as fixed by this focused verification.

## Source provenance

The checker base revision is
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Its source-built executable uses
the current 21-file Nim/nimble inventory, including working-tree contents.
The ordinary frontend snapshot matches all **292** current C++ source/header
files, the compiler executable, build flags and binary digest; it is reused only
for ordinary builds after a fresh whole-frontend Kenbi gate. Instrumented
frontend builds remain separate. Inventory fingerprints hash project-relative
paths and SHA256 values as sorted, two-space JSON without a trailing newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `761c6a771a08e045aaea3b4db39b1edde8a73667e74a249bf7e82421a0ee79d5` |
| Frontend source inventory | `0470904826ec6c35796d1e26a04c8c3585a1e5231dd6b2022945b350d17b1426` |
| Ordinary frontend executable | `9829a2d8540e07a506ff1a88eca095e957efe6408f692d777427e575aa49f968` |
| frontend/cpp/dynamic_array_elements.cpp | `2c4ae339895fee1b9f25a5f050c69fdad4b77b960d1c024b94c9c1e7c2936992` |
| kir/dynamic_array_elements.go | `5a87176607fc3ac27fe02e57349135bd10e9595902af369a914a66a5d0ad2f0a` |
| kir/dynamic_collections.go | `446a5f1e6d7321e555e0a0434c5af06d30c7b5d09ff3a234757fe3f21528971a` |

## Temporary artifact cleanup

After the final test processes completed, the task-owned checker copy, checker
binary, Nim cache, ordinary frontend snapshot, Go build cache, reduced static
probes and temporary logs were removed: **4,128 files / 401,643,599 logical
bytes**. The task locator was also removed. Per-test temporary directories are
cleaned by the harness; no persistent application or compiler cache is added.
