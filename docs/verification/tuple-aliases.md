# Tuple alias verification

Run date 2026-11-11.

The frontend shares tuple lookahead and positional field naming across
ordinary annotations, alias collection and tuple projection. Module-level
tuple aliases use the existing dependency resolver and structural-record
materialization. Local aliases retain lexical scope and generic copy
checks. The KIR tuple representation carries the resolved element types.
[API reference](../cpp-tuple-aliases.md)

The native fixture spans twelve scalar families. It imports renamed tuple
aliases through a four-module graph, re-exports source types, constructs
aliased arrays, records and callback types, invokes local generic aliases,
and reconstructs Maps from saved pairs. The handwritten Go observations
compare every scalar, string byte, floating-point bit pattern, array
element and key/value association.

Separate cases cover class getters and methods, once-only destructuring,
module and local forward-name rules, trailing commas, explicit singleton
tuples, nested arrays, callback/generic commas, constant-bound commas and
the 64-element boundary. Invalid shapes, unknown names, cyclic aliases,
unproved generic storage, excessive depth and 65-element tuples produce
normal source errors. A scalar tuple example runs in the freestanding
profile.

Run the focused suite with a source-current Kenbi executable.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(TupleAlias.*|MapPairsModules|MultipleResults.*|TypeAliases.*|ArrayAlias.*|FunctionAlias.*|LocalTypeAliases|ExtentExpressions(Forms|AliasConversions|Rejections|Limits|BuiltinShadowing))$' \
  -skip 'LocalTypeAliases/CompilerMemory' -count=1 -v -timeout=30m
```

The tuple-alias compiler workload instruments the new module graph, class
effects, accepted shape cases and normal rejection paths. Existing tuple
results, scalar/fixed-array/function aliases, local aliases and constant
array-bound groups supply the regression workload.

## Results

The tuple-alias matrix passed **512 input pairs × twelve scalar families**
under Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan and full Valgrind.
All tuple, array and Map contents matched handwritten Go, including exact
floating-point bits and owning string bytes. Aliases erased before canonical
KIR transport.

The class getter/method trace matched **123** on 17 inputs. The eight shape
cases passed both Clang UBSan builds, ASan/UBSan and full Valgrind, including
explicit singleton tuples and 64-element tuple aliases. All 16 rejection
cases returned ordinary errors. The CLI example returned **42**.

The accepted freestanding invocation passed in **93.593s**, including the
source-current Kenbi gate. The object audit and 203 Go comparisons passed
with a two-field record budget. Budgets zero and one were rejected.
The earlier **720.315s** batch omitted that required budget in its
freestanding fixture and recorded its rejection. Every other group in
that batch passed. The corrected freestanding fixture was then verified
separately.

Kenbi's ownership, bounds and initialization controls passed before C++
compilation. All **172 translation units** and **559 reported function-name
entries** had file-wide scope on the three axes, zero findings and zero
unsafe vouches. The new shared file's two functions also passed an
independent three-axis scope check.

The instrumented compiler passed **26 graphs**, including ten accepted
programs and 16 normal rejections. ASan/UBSan reproduced ordinary KIR,
diagnostics and exit status in **206.74s**, including its compiler build.
Full Valgrind reproduced them in **34.56s**, treating all leak kinds as
errors. Six LSan groups across the main and corrected freestanding runs
were skipped after runtime controls reported ptrace incompatibility.

## Build and regression checks

The CMake/Ninja target includes the new tuple helper and built successfully
with Clang. Its frontend emitted byte-identical KIR to the verification
frontend for both `tuple-aliases.kirsrc` and `map-pairs.kirsrc`.

Existing fixed-array and function aliases, constant array expressions,
local aliases, multiple results and scalar aliases passed. The restored
Map-pairs module test exported and imported a standalone tuple alias and
passed all five native modes. The older local-alias matrix also passed
512 input pairs across twelve value families.

Coverage-report, source compiler and source CLI tests passed. Scoped Go
vet passed for KIR and those three packages.

## Inventory

The original source plan contains **48 usable goals**, with two complete
and 46 partial. The selected C++ low-level inventory contains **six
complete, 22 partial and nine pending** goals. The managed inventory has
18 partial families. Tuple aliases extend the existing type and tuple
goals. [Source plan](../cpp-source-progress.md) · [Correspondence](../cpp-hakuryu-correspondence.md)

## Provenance

The Linux amd64 run used Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1,
Go 1.26.10, CMake 3.22.1 and Ninja 1.10.1. Kenbi was built from 21 current
files at revision `ff75a5db81d1badb37a546f8efb104499653bb28`. Their
contents matched the local checkout. The ordinary frontend snapshot
matched all 307 C++ source/header files and the Clang executable hash.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `01077a4a157057a379a7a94fad5f1f300c4e9b42ac279637862bd161bc43ec60` |
| Checker executable | `faacfa2238e6ee14c2d7aab1ccf5dcd6d22cc6cdbd783a61ea4b0a8215ed4d38` |
| Frontend source inventory | `461ec691163c48bc9f86c738e75ae11b06a54f2d2ac2801d20ae5c1b1e4046c9` |
| Ordinary frontend executable | `1210a3a29f8cbf892abf2a3e8f578cb8e689e57f9da9e18092870515fbc861be` |
| CMake source manifest | `c4dd90b2d590f8ddee243d353d981f53da78aa2e0d796a132148f383f15dca6d` |
| CMake frontend executable | `e3ec0501fc5f1b1bf2926d89bdb0f245134b06939ff34205e2394c1b082f3af5` |

## Temporary files

The run removed 3,396 task-owned files totaling 357,567,812 bytes, including
the checker build, frontend snapshot, CMake build, Go cache and logs.
Test helpers cleaned their generated native programs and per-test directories.
