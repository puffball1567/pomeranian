# Array callback overload and static-reference verification

Date: 2026-11-10.

This records the [array callback selection profile](../cpp-array-callback-overloads.md).
A separate frontend helper filters ordinary callback overloads by exact typed
operands. Shared accumulator types provide seed context; competing types use
independent seed evidence. A private checked wrapper preserves one-time seed
checking and its original runtime position. Static normalization reuses class
qualifier checks before generic deduction or overload selection. Existing
callback result, copyability and non-null rules remain in force. No KIR schema,
backend emitter, allocation policy or public template ABI change is required.

## Corpus and independent model

A five-file source diamond publishes ordinary overload groups through named,
default and namespace imports. Reexported names retain one defining group.
Each principal family has one exact overload per scalar/string type. Unrelated
aggregate/function parameters and an invalid uint8 index candidate do not
supply context or become matches. A source class supplies static overloads,
required partial generic prefixes, defaulted generics and ordinary generic
static references.

The matrix compares **1,024 distinct input rows × twelve families**: eight
fixed integer widths, boolean, float32/float64 and owning byte strings. Dynamic
lengths range from zero to five; fixed inputs contain three elements. Per
family and row it compares **nine complete dynamic arrays, three complete
fixed arrays, six scalar/string results and eleven metrics**. That is
**110,592 dynamic arrays, 36,864 fixed arrays, 73,728 values and 135,168 metrics**
per executed mode. These are serialized observations, not unique API goals or
a language coverage percentage.

The independent handwritten Go map/fold models and direct Go filter/find/flatMap
calculations construct expected values from fixture inputs. They neither parse
emitted C++ nor derive results from KIR. Float observations preserve exact bits;
strings compare every byte, including NUL and multibyte heap-backed payloads.
The generic-inference and overload matrices share the same observation harness
and Go models, with independent source declarations. Cases cover identity/index
mapping, filtering, fixed/owning flattening, sorting, predicates, searches, both
fold directions, typed seeds, void visitation, empty inputs and nonempty fixed
arrays. Unique descending index keys exercise actual reverse ordering. The
all-equal comparator only checks existing small-array behavior; it does not
establish a new arbitrary equal-key ordering guarantee.

Composition checks independent copies of owning records with nested string
arrays/callback fields, arrays of ordinary function values, narrow uint8 and
uint64 accumulator overloads, shared empty-array seed context, zero-length fixed
arrays, explicit function annotations for ambiguous arities, partially specified
static generics and preserved complete explicit/default selections. The matrix's
function-parameter seeds also verify that checked lexical symbols are not
resolved a second time after selection.

An independent Go trace compares **13444**, **13444123444**,
**134441234441777**, **1344412344417771555**, followed by result **9**. Source,
callback getter, seed and bodies execute once in order. The getter's nullable
function value has an explicit non-null fallback. A default-bearing indexed
callback receives actual indices: its default expression would add marker 9,
which is absent from the trace. A static generic mapping body executes once per
element. Concrete C++/C scalar wrappers compare **64 pairs × two uint64 results**,
including wraparound, while private overload/generic machinery cannot escape
public headers. The CLI example returns 42.

Twenty-one invalid graphs reject ambiguous unary/indexed candidates, result-
directed tie breaking, missing exact element/index matches, unsupported rest
function values, explicit type arguments on ordinary groups, competing narrow
accumulators without seed evidence, seed range errors, invalid reduction/sort
results, unresolved or constrained static generics, frozen defaults, shadowed
class/function qualifiers, nullable getter callbacks, generic overload groups,
ambiguous empty seeds and standalone unresolved group values. Invalid sources
must produce no C++ and exit normally with status 1. They are never compiled as
native programs.

The compiler memory corpus contains **24 graphs**: the valid source diamond,
composition and effect programs, plus all 21 normal rejections. Retained
partial-type/default/rest/generic-collection/module-overload declaration checks
run together. One stale imported-overload rejection is corrected to pass too
many arguments: a typed const alias already preserves declaration defaults,
so omitting its defaulted operand is valid. An explicit positive control keeps
that existing behavior. No production default rule is changed for that fixture.

## Verification policy

A fresh current-source Kenbi precedes C++ compilation. Static-only positive
controls detect double free, unvalidated indices and uninitialized reads.
Ownership, bounds and initialization must be file-wide for every frontend and
integration unit, with no findings and no unsafe vouches. Reported modeled-
function counts are not allocation counts or unrestricted safety proofs.

Generated programs use selected Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan
and full Valgrind modes. Compiler checks compare exact ordinary KIR/diagnostics
under ASan/UBSan and full Valgrind, including normal rejection paths. All leak
kinds are enabled and treated as Valgrind errors. ASan's integrated leak detector
is disabled. Standalone LSan receives credit only if an independent runtime
control is usable. No deliberate native crash, concurrency test or TSan result
is added.

## Executed results

The complete focused invocation passes in **487.769s**, including a fresh
whole-frontend static gate and instrumented compiler build. The preliminary
transport probe identified the stale const-default rejection described above;
after its fixture correction, the full current batch passes without changing
production default behavior.

| Group | Accepted result |
| --- | --- |
| 1,024-input twelve-family matrix | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan and full Valgrind pass; 111.40s |
| Owning composition, static generics and seed selection | All five executed modes pass; 14.35s |
| Independent Go effect trace | All five executed modes pass; 8.05s |
| CLI example | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 7.03s |
| Separate C++/C scalar clients | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 9.48s |
| KIR transport | All three valid graphs pass; 0.42s |
| Rejected source cases | All 21 reject normally without C++ output; 0.07s |
| Retained declaration checks and const-default positive control | Pass; 0.69s |
| Compiler ASan/UBSan | All 24 graph cases match ordinary KIR/diagnostics; 207.56s including the fresh instrumented build |
| Compiler full Valgrind | All 24 graph cases match ordinary KIR/diagnostics; 34.67s |
| Progress/evidence/generated-document and source-driver tests | Pass; reporting 22.255s |
| Scoped Go vet | Pass for KIR, reporting and source drivers |

Native memory checks report no errors. Invalid source graphs exit normally
with status 1. Four accepted LSan groups skip after independent controls report
ptrace incompatibility; **no LSan leak-free credit** is assigned. Group times
include checking/compilation where applicable, not just program runtime.

Fresh source-built Kenbi checks **168 translation units / 554 reported
function-name entries**. Ownership, bounds and initialization are `mode=file`
for every unit, with zero findings and no unsafe vouches. Static-only positive
controls for all three axes pass. These scope counts are not allocation counts
or unrestricted proofs of memory safety.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Checker revision observed during source revalidation:
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. All **21** current Nim/nimble CLI
files, including working-tree contents, match the copied source-built checker.
Commit identity alone is not used to establish recency.

The ordinary frontend snapshot matches all **300** current C++ source/header
files. Reuse requires a fresh whole-frontend Kenbi gate, matching source,
compiler, flags and executable hashes. Instrumented builds never reuse the
ordinary executable. Inventory hashes use sorted project-relative paths and
SHA256 values as sorted, two-space JSON without a trailing newline. The ordinary
build uses C++20 with `-Wall -Wextra -Werror -O1 -gdwarf-4`.

Production changes are isolated in `array_callback_overloads.cpp/.hpp`, static
normalization/selection hooks in `array_callback_inference.cpp` and CMake
registration. The normal expression checker, generic resolution helpers and
backend validators retain final authority over the selected function.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `84801e8f7011bb2b34600ac8919a493c8f77c80562ff72d7e2ce47c4eb3e1c3f` |
| Frontend source inventory | `01d485ac8d24f246a4dfc6a91dbba1c0d1a0ca7cfa3b432db0c720badc707358` |
| Ordinary frontend executable | `ca84a2b1cbb8590bb11618171cccd0c226c08c2e95d297a564190ca682d68afc` |

## Progress accounting

Source goals remain **2 supported / 46 partial / 0 pending**, with **48/48**
having usable scope and **2/48** closing the declared goal. Selected low-level
correspondence remains **6 supported / 22 partial / 9 pending**, or **28/37**
usable. All **18** managed families remain partial. This expands existing
function/array/callable/static/module scopes without changing goal statuses,
denominators or the version-2 goal fingerprint:
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These are explicit work lists, not exhaustive C++/TS/npm compatibility or
remaining-effort estimates.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayCallbackOverloads.*$' -count=1 -v -timeout=25m
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable, Nim
cache, ordinary frontend snapshot, Go build cache, manifests and logs were
removed: **3,214 files / 278,403,675 logical bytes**. The locator was also
removed. Per-test generated native programs and compiler directories are
cleaned by the harness. No persistent application/compiler cache is added.
