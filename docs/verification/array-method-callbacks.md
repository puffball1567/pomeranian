# Immediate array method callback verification

Date: 2026-11-11.

This records the [source method callback profile](../cpp-array-method-callbacks.md).
The frontend checks and snapshots a copyable receiver, retains field/getter
precedence, resolves a source method and supplies its receiver as the first
synchronous environment operand. Generic deduction reuses receiver and array
operand evidence. A shared exact overload selector accounts for the environment
prefix before checking visible operands and seeds. The argument checker obtains
its current argument reference after lowering may grow the operand vector;
retaining the earlier vector reference would be invalid. Checked wrappers must
disappear before KIR transport. No backend emitter/schema or allocator policy
changes are required.

## Independent model and corpus

A five-file source diamond exposes ordinary overloaded extension methods through
named imports while a local source class supplies generic instance methods.
A **1,024-input × twelve-family** matrix covers eight integer widths, bool,
float32/float64 and owning byte strings. Dynamic lengths range from zero to
five; fixed inputs contain three elements. Per family/row it compares **nine
complete dynamic arrays, three complete fixed arrays, six scalar/string values
and eleven metrics**. This yields **110,592 dynamic arrays, 36,864 fixed arrays,
73,728 values and 135,168 metrics** per executed mode. These are observations,
not unique API goals or a language coverage percentage.

Independent handwritten Go map/fold models and direct filter/find/flattening
calculations construct results from input fixtures. They neither parse emitted
C++ nor derive expected values from KIR. Strings compare every byte, including
heap-backed NUL/multibyte payloads; float values retain exact bits. The method,
generic-function and ordinary overload matrices share an observation harness
and Go models, with independent source declarations. Unique descending index
keys exercise actual reverse ordering. An all-equal comparator only tests
existing small-array behavior, without a new arbitrary equal-key order promise.

Cases cover class generics, required explicit prefixes, defaults, imported
extension overloads, indices, predicates, fixed/owning flatMap results, both fold
directions, searches, sorting, eager seeds, void bodies, empty inputs and full
fixed arrays. Matrix receivers include heap-backed strings. Composition checks
owning records with nested string arrays/callback fields, receiver-dependent
class bodies, independent result mutation, receiver/element-correlated generic
extensions, fully selected explicit/default type arguments on instance methods, typed competing
accumulators and context-typed empty array seeds. A mutable fixed-array receiver
parameter receives an independent value on every invocation: results 10/12 and
the original receiver 10 remain distinct. Function-valued fields retain
precedence, and empty fixed inputs still carry concrete element evidence.

A handwritten Go effect model compares all seven results of the source trace.
It covers left/right reductions, source factories, receiver factories, instance
bodies, forEach, generic map and empty map/reduce. Receiver fields determine
body markers, so an incorrect receiver value changes the trace. Receiver/seed
factories execute once, including empty input, and a defaulted index producer
is never called because the algorithm supplies actual indices. The effect
state uses defined uint64 arithmetic and compares complete serialized values.
Concrete C++/C clients compare **64 input pairs × two uint64 results**, including
wraparound, while receiver/generic/overload machinery remains private. The CLI
example returns 42.

Twenty-one rejection graphs cover ambiguous unary/indexed method overloads,
result-directed selection, missing exact element/index matches, unresolved or
constrained generics, frozen defaults, rest method values, incompatible/range-
invalid seeds, shadowed extensions, receiver/input type conflicts, noncopyable
owners, nullable getter/field callbacks, void/invalid fold results, unresolved
standalone generic values, excess type arguments, ambiguous empty seeds and
unproved symbolic copyability. Invalid source produces no C++ and exits normally
with status 1; it is never compiled as a native program. The compiler memory
corpus contains **24 graphs**: the valid module diamond, composition and effect
programs plus all 21 normal rejections. Retained generic/static/ordinary callback,
partial-type/default/rest and source-overload declaration checks run together.

## Verification policy

A fresh current-source Kenbi must pass before C++ compilation. Static-only
positive controls detect double free, unchecked indexing and uninitialized
reads. Ownership, bounds and initialization are file-wide for every frontend
and integration unit, with zero findings and no unsafe vouches. Reported
function counts are not allocations or unrestricted safety proofs.

Generated programs use selected Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan
and full Valgrind checks. Compiler memory checks compare exact ordinary KIR or
diagnostics under ASan/UBSan and full Valgrind, including normal failures.
Valgrind enables all leak kinds and treats them as errors. ASan integrated leak
detection is disabled; standalone LSan receives credit only after an independent
runtime control succeeds. No intentional native crash, concurrent workload or
TSan result is added.

## Executed results

The complete focused invocation passes in **605.288s**, including a fresh
whole-frontend static gate and an instrumented compiler build. The preliminary
transport/declaration probe also passes; final runtime checks include the
receiver-field-dependent bodies and the actual noncopyable-owner case.

| Group | Accepted result |
| --- | --- |
| 1,024-input twelve-family matrix | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan and full Valgrind pass; 153.70s |
| Owning composition, receiver mutation and seed contexts | All five executed modes pass; 14.10s |
| Independent Go effect trace | All five executed modes pass; 7.35s |
| CLI example | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 7.30s |
| Separate C++/C scalar clients | Clang O0/O2 + UBSan, ASan/UBSan and Valgrind pass; 9.79s |
| Canonical KIR transport | All three valid graphs pass; 0.72s |
| Rejected source cases | All 21 reject normally without C++ output; 0.08s |
| Retained declaration/transport checks | Pass; 2.11s |
| Compiler ASan/UBSan | All 24 graphs match ordinary KIR/diagnostics; 275.72s including the fresh instrumented build |
| Compiler full Valgrind | All 24 graphs match ordinary KIR/diagnostics; 39.24s |
| Progress/evidence/generated-document and source-driver tests | Pass; final reporting 14.653s |
| Scoped Go vet | Pass for KIR, reporting and source drivers |

A separate normal compiler probe confirms that the Box receiver is rejected at
the independent-copyability gate, not by an unrelated constructor/name error.
Native memory checks report no errors. Invalid graphs exit normally with status
1. Four accepted LSan groups skip after independent controls report ptrace
incompatibility; **no LSan leak-free credit** is assigned. Group times include
checking/compilation where applicable and are not application runtime benchmarks.

Fresh source-built Kenbi checks **169 translation units / 556 reported
function-name entries**. Ownership, bounds and initialization are `mode=file`
for every unit, with zero findings and no unsafe vouches. Positive controls
for all three axes pass. Scope counts are not allocations or unrestricted
proofs of memory safety.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Kenbi revision observed during source revalidation:
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. All **21** current Nim/nimble CLI
files, including working-tree contents, match the copied source-built checker.
Commit identity alone is not used to establish recency.

The ordinary frontend snapshot matches all **302** current C++ source/header
files. Reuse requires a fresh complete static gate, matching source, compiler,
flags and executable hashes. Instrumented builds never reuse the ordinary
executable. Inventory hashes use sorted project-relative paths and SHA256 values
as sorted, two-space JSON without a trailing newline. The ordinary build uses
C++20 with `-Wall -Wextra -Werror -O1 -gdwarf-4`.

Production changes are isolated in `array_method_callbacks.cpp/.hpp`, the
shared candidate selector in `array_callback_overloads.cpp/.hpp`, the method
hook in `array_callback_inference.cpp`, reference acquisition in `check.cpp`
and CMake registration. Ordinary method visibility, receiver constraints,
field/getter lowering and backend validators retain their existing checks.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `cc3581b80832e5b4a730d64fd87bc92dab18bc1c9fadb980cc8f1bc8de13d1cf` |
| Frontend source inventory | `fd76f8b0d4fcc71163976710f7fd0df918208219f070f1bbb213d55e24e836f0` |
| Ordinary frontend executable | `75a0e25834fdde51362b21b3570ab0e21faf73f8b6affd5d6f160e05832f41ab` |

## Progress accounting

Source goals remain **2 supported / 46 partial / 0 pending**, with **48/48**
having usable scope and **2/48** closing the declared goal. Selected low-level
correspondence remains **6 supported / 22 partial / 9 pending**, or **28/37**
usable. All **18** managed families remain partial. Existing callable/method/
array/module scopes expand without changing statuses, denominators or the
version-2 goal fingerprint:
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These are work lists, not complete C++/TS/npm compatibility or effort estimates.

Reproduce with a current-source checker from the project root:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayMethodCallbacks.*$' -count=1 -v -timeout=25m
```

Existing [full-suite limitations](native-scalars.md#full-suite-limitation) are
not claimed fixed by focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable, Nim
cache, ordinary frontend snapshot, Go build cache, source/diagnostic probes,
manifests and logs were removed: **3,249 files / 311,078,449 logical bytes**.
The locator was also removed. Per-test native programs and compiler directories
are cleaned by the harness. No persistent application/compiler cache is added.
