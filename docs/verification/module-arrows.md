# Module-level generic arrow verification

Date: 2026-11-09.

This records the [module arrow contract](../cpp-module-arrows.md). The frontend
admits a module `const` generic arrow through the existing function checker,
preserving its immutable declaration identity and existing restrictions on
rest parameters and overloads. The source default-export extractor supplies a
collision-free name for anonymous generic arrows and anonymous generic functions.
No KIR schema change or new lowering node is required. Existing fixed/dynamic
selection emission uses const iterators so its generic bodies pass the required
static bounds gate; forward/reverse callback positions and typed boolean values
retain their existing behavior. The [reduced static report](kenbi-generic-selection-bounds.md)
records the correctly configured checker limitation without executing the example.

## Corpus and independent reference

Five source modules define generic arrow operations, two anonymous default
exports, a reexporting API and twelve concrete callers. The runtime matrix
compares **64 input pairs × twelve scalar families**: eight signed/unsigned
integer widths, booleans, float32/float64 and owning byte strings. Each family
compares **four complete owning arrays, twelve complete scalar values and one
equality result**. Arrays retain lengths and all elements. Scalar floats are
serialized by their exact bit patterns, strings by all bytes in hex; their
embedded NUL and multibyte/heap-backed payloads are preserved.

The handwritten Go model constructs slices, clones them for independent updates,
filters by typed equality and chooses expected scalar values directly. It does
not parse emitted C++ or use KIR for expected results. Floating NaNs retain
their payloads in copies and do not match an equality filter. Signed zero bits
are preserved separately from equality. The input flags select both conditional
paths. Expected results cover recursion, inference, explicit type arguments,
type defaults overridden by a contextual callable signature, omitted/provided
value defaults, default-bearing function references, module/reexport aliases,
body-only lexical type parameters and synchronous immutable captures.

Canonical KIR encode/decode is checked. Four equivalent named-function/module-
arrow source pairs require byte-identical KIR, covering unconstrained identity,
integer arithmetic, type/value defaults and a captured lexical arrow. The CLI
example uses typed function references and generic Map updates with copied
state and returns 42.

Source failure checks cover unsupported operators on unproved parameters,
duplicate type parameters, required parameters after defaulted parameters,
wrong bounds/arguments/callable types, reassignments, leaked type-parameter
scope, newly declared local generic arrows, rest/value-receiver arrows, C ABI,
overloads and mutable/escaping/resource captures. Separate project graphs reject
duplicate default exports, unsupported bounds and duplicate parameters on an
anonymous default function. No rejected native application is executed.

## Executed results

The final focused runtime/regression batch passes **eight top-level groups**
in **214.700s**. Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go
1.26.10 on Linux amd64.

| Workload | Executed checks | Group elapsed |
| --- | --- | ---: |
| 64 pairs × twelve families, complete arrays/scalars | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 37.26s |
| Four equivalent named/arrow source pairs | Byte-identical canonical KIR | 0.04s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.11s |
| Separately compiled C++ client and scalar C ABI calls, 64 × two values | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 4.81s |
| Existing named generics, source modules and ordinary arrows | Transport and positive/negative declaration regressions | 1.11s |
| Existing selection: 1,024 inputs × twelve types plus 128 effect rows | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 64.47s |
| 22 source rejection graphs | Normal failure without native output | 0.06s |
| Freestanding and two native ABI boundaries | Rejection before native output | 0.01s |
| Compiler: 23 project graphs | ASan/UBSan and full Valgrind | 275.26s |

The compiler corpus contains one valid five-module graph and the 22 rejection
graphs. All **23 ASan/UBSan** and **23 Valgrind** cases pass, including exact
baseline output/diagnostic comparisons and normal status-1 failures. The ASan
group takes **241.50s**, including a fresh instrumented frontend build; its
Valgrind group takes **33.52s**. The compiler subgroup used the same current C++
source as the final runtime batch. Earlier generated indexed selection was
rejected by the static gate and replaced before successful native execution.
Group times include static checking and compilation, not application speed.

The existing selection matrix observes four complete arrays, four checked
found/missing records and three fallback values per type, plus two captured/
fallback arrays. It checks all five selection operations, callback indices,
first/last traversal, empty/no-match cases, boolean materialization, scalar/
floating/string copies and source snapshots. The 128 repeated effect rows
check five traces, eager fallbacks, reverse and short-circuit order, and discard
cleanup. This is evidence for the shared iterator emitter, not a special case
for arrow syntax. Public library headers expose neither the private generic
arrow nor a native template interface.

Fresh source-built Kenbi runs before native compilation. Static positive
controls must detect double-free, unchecked indexing and uninitialized reads
without executing those invalid examples. The full frontend gate checks **165
translation units / 549 reported function-name entries**, with ownership,
bounds and initialization all `mode=file`, zero findings and no unsafe vouches.
Generated integration units require the same three file-wide axes. The zero
modeled memory-function count is not an allocation count or proof of every
program path.

Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99` without reported errors. ASan
halts on errors with integrated leak detection disabled. Four LSan groups in
the final runtime batch and one compiler LSan group skip after their independent
control reports ptrace incompatibility. None receives leak-free credit.
No new concurrent native workload or TSan result is claimed.

Focused KIR selection validation/emission checks pass in **0.007s**. A Go race
run covering selection, generic callable and collection constraints/transport
passes in **1.165s**. Three existing function-value native/Go regression tests
pass with the configured source-current checker in **25.335s**. Scoped Go vet
passes for KIR, reporting and source compiler/CLI drivers. Progress/evidence/generated-document checks pass in **15.177s**; source
compiler and CLI checks also pass (cached in the final check).

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendModuleArrows.*$' -count=1 -v -timeout=25m
```

Only ordinary frontend builds reuse a temporary snapshot after a fresh whole-
frontend gate. Current source, compiler, flags and binary hashes must match;
instrumented builds never reuse the ordinary binary.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
The current **21-file** Nim/nimble CLI inventory, including working-tree contents,
matches the copied source-built checker. The ordinary snapshot matches all
**295** current frontend C++ source/header files. Inventories hash sorted
project-relative paths and SHA256 values as sorted, two-space JSON without a
trailing newline. The new frontend behavior changes `parser.cpp` and
`source_default_exports.cpp`; the backend iterator change is in
`kir/dynamic_selection_emit.go`.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `283e481a297bac8b39930c6aff71508bbe76ad77b29bc2fa9e521099ee638a0f` |
| Frontend source inventory | `9ed6f2f1d8003dc5c01b833e0e72fdda4142a99eb544350d3be3b0d0124dc359` |
| Ordinary frontend executable | `53fcb55f2eace16890e2534e4dac9bb1217689c7a373beeaa39e54c28c3f4184` |
| Selection emitter | `e7532ceedd6a923e152382bcbff120ff2416c53881220abac2747ae1ed464aa3` |

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**, with
**48/48** having usable scope and **2/48** fully supported goals. Selected
low-level correspondence remains **6 supported / 22 partial / 9 pending**,
with **28/37** having usable scope. All **18** managed families remain partial.
Generic/function/callable/module scopes expand; no goal status or denominator
changes. The version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These are capability checklists, not a percentage of the complete C++ language,
TS/npm compatibility, API size or remaining engineering work.

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, the task-owned checker sources/executable,
Nim cache, frontend snapshot, Go build cache, static bounds reduction,
source manifests and temporary logs were removed: **4,179 files /
415,851,280 logical bytes**. The locator was also removed. Per-test
compiler and generated-program directories are cleaned by the harness; no
persistent application/compiler cache is introduced.
