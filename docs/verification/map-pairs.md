# Map pair snapshot verification

Run date 2026-11-11.

The checked surface adds `mapPairs`, `mapFromPairs`, `Map.pairs()` and direct
Map `[key,value]` loop bindings. The frontend selects a positional pair
snapshot before lowering the loop. KIR records carry the two existing
tuple fields, and the C++ emitter reuses the entry snapshot and
reconstruction builders. [API reference](../cpp-map-pairs.md)

Source transport compares direct and explicit pair iteration over all
120 scalar key/value profiles. The native matrix selects 21 profiles
covering the ten concrete key families and twelve scalar value families.
For each input, it compares seven complete Maps or associated pair
snapshots against independently constructed Go maps. The observation
protocol sorts keys and rejects duplicate snapshot entries. The language
preserves unspecified traversal order. Float observations retain their
raw binary representations.

The effect fixture checks once-only input evaluation, source mutation,
discarded snapshots, nested mutable patterns, holes, labeled control
flow, early return and source-name shadowing. A module case exports
conversion wrappers with inline pair types, and the CLI example compiles
through the normal source entry point.

KIR contracts cover 320 pair-conversion signatures, including owning
arrays, records, nested Maps and callable values. Negative tests cover
arity, metadata, result types, pair lengths, key eligibility, fixed
versus owning arrays, const bindings and hosted allocation requirements.

Run the focused native batch with a source-current Kenbi executable.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(MapPairs.*|MapRanges|SequenceSnapshots)$' \
  -skip '(MapRanges|SequenceSnapshots)/CompilerMemory' -count=1 -v -timeout=30m
```

The pair suite instruments the compiler's valid and normal-error graphs.
The existing Map-range and sequence-snapshot groups provide source,
runtime, library and indexed-loop regressions.

## Pair results

The native pair matrix passed **96 inputs × 21 profiles**, comparing seven
complete Maps or paired snapshots per profile. Clang O0 and O2 with UBSan,
GCC with UBSan, ASan/UBSan and full Valgrind passed. Source transport passed
all **120 scalar key/value profiles**, including canonical KIR equality
between direct and explicit pair iteration.

The effect fixture passed in all five native modes. It checked trace
**111** for all four input sizes, including empty Maps. The nested-pattern
result was **24**, labeled control flow returned **2**, and the early-return
and shadowing results matched their Go observations. The CLI example
returned **42**.

The initial module fixture used a standalone tuple alias, which the current
source type parser rejects. The corrected fixture uses inline tuple types
in its exported function signatures. Its separate test passed all five
native modes in **112.039s**, including the current-source Kenbi gate.
The ordinary module result matched the Go byte length **27**.

Subsequent tuple-alias work restored the standalone alias in this module
fixture and verified the original alias-based form in all five native modes.
[Tuple alias verification](tuple-aliases.md)

The initial **914.067s** invocation recorded that module fixture failure.
Its remaining pair, Map-range and sequence-snapshot groups passed.
The corrected module group was verified by the separate successful
invocation above.

Kenbi passed its ownership, bounds and initialization positive controls
before C++ compilation. All **171 translation units** and **558 reported
function-name entries** had file-wide scope on the three axes, zero findings
and zero unsafe vouches. The instrumented compiler passed **18 graphs**,
including two valid programs and 16 normal rejections. ASan/UBSan reproduced
the ordinary KIR or diagnostics in **216.23s**, including its build. Full
Valgrind reproduced them in **23.47s**, treating all leak kinds as errors.

KIR validation and emission passed **320 pair-conversion signatures** and
the existing Map entry/value regressions in **1.226s**. Coverage-report,
source compiler and source CLI tests passed. Scoped Go vet passed for KIR
and those three packages.

## Existing iteration regressions

The Map-range groups passed in **158.83s**, including all 120 transport
profiles, normal source rejections, a 96-input matrix across 21 native
profiles, effects, modules and scalar C/C++ library clients.

Sequence-snapshot groups passed in **94.11s**, including 42 source input
graphs, full array results, **641 byte-string rows**, effects, library
clients, the example, freestanding indexed iteration and previous access
checks. The accepted native groups include ASan/UBSan and full Valgrind
where selected by their test harness.

Eleven LSan groups in the main invocation were skipped after independent
runtime controls reported ptrace incompatibility. Full Valgrind supplies
the executed leak checks for those workloads.

## Inventory

The source plan has **48 usable goals**, including two complete and
46 partial. The selected C++ low-level inventory has **six complete,
22 partial and nine pending** goals. The managed inventory has 18 partial
families. The concrete Map operation inventory now contains **14 operations**,
and the collection tables contain **nine Map methods**.
[Source plan](../cpp-source-progress.md) · [Correspondence](../cpp-hakuryu-correspondence.md)

## Provenance

The Linux amd64 run used Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go
1.26.10. Kenbi was built from 21 current files at revision
`ff75a5db81d1badb37a546f8efb104499653bb28`. The copied checker sources matched
the local checkout. The ordinary frontend snapshot matched all 305 C++
source and header files and the Clang executable hash.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Checker executable | `6a615fd306b0d870fbd3ed107a54b4e4885cbaf6d8c9292a6c90241a798e4023` |
| Frontend source inventory | `40f40c143daed8ef9ea08678203db1663ebd44cc9e50bb0af104d1803a2d8cfe` |
| Ordinary frontend executable | `decd457acd9b6ae50ad6cd77e5c9362a824e72f1951fcc7abbc8d74e2308e18f` |
| Pair backend source inventory | `0ddd05651ed417b25f83a8462e5a7ada958d6f0dd335d25abaf6eb73b98ddec7` |

## Temporary files

The run removed 3,234 task-owned files totaling 289,512,923 bytes, including
the checker build, frontend snapshot, Go cache and logs. Test helpers
cleaned their generated native programs and per-test directories.
