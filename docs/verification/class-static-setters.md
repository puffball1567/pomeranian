# Static setter verification

The later [constructor integration](constructor-static.md) extends initialization
groups; constructor-composition exclusions below describe this record's
original scope.

Date: 2026-11-19.

The [static setter profile](../cpp-class-static-setters.md) adds class-qualified
property writes and ordered updates. Source-only statements lower to existing
calls/branches before typed KIR. No KIR schema, backend runtime, backing static
storage or manual memory-management API is added.

## Behavioral evidence

The primary workload compares **512 input pairs × 13 complete uint64 values =
6,656 observations per completed native mode** with handwritten Go. A reviewed
native scalar trace records getter/RHS/setter ordering, direct writes without
getter reads, quoted/alias selectors, early returns, nested setter calls and
for-loop update actions. Boolean and nullable-callable updates include reached
and skipped RHS/setter paths. Payloads include floating values, binary owning
strings, destructured string-bearing records, callbacks, a mutable borrowed Box
and an independently consumed Box. Canonical KIR round-trips and contains no
source class/write/reference/checked-value markers. Inferred mutable borrow and
consume parameter modes are asserted separately.

A second **512 × 8 = 4,096 observation** matrix covers controlled source errors
from private scalar setters, explicit catching, unsigned arithmetic wrapping,
wide shifts, decrement and retained mutable owner arguments. It introduces no
intentional process crash or resource-exhaustion workload.

Independent C++ models use explicit static functions, staged update operands,
`std::unique_ptr` borrowed/consumed arguments, binary `std::string` values and
caught integer exceptions. Each model compares **1,024 complete evaluations**
directly with generated C++: **13,312 effect values** and **8,192 error/owner
values**. Independent Go checksums **12034438953098772471** (effects) and
**18124516997968258563** (errors/owners) cover all returned values. Native matrices
use Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.

Nine shape programs return **42**, covering optional void syntax, class aliases,
quoted selectors, statement increments, mutable and consumed owners, local arrow
bodies, uint8 wrap, boolean reach/skip, internal-name collision avoidance and
caught source errors. The accepted **64 static declaration** boundary is also
parsed and validated as typed KIR.

The public CLI example mutates a retained automatically managed Box and returns
**42**. A separate source module supplies a helper through a scoped namespace
alias; public scalar C++/selected C ABI wrappers are exercised from a separately
compiled C++ client. **512 inputs × 2 complete values = 1,024 observations per
mode** cover wraparound and retained-owner mutation. This does not publish a
native class/property ABI or establish a new standalone C-client test.

## Diagnostics and compiler memory

Twenty-six rejected sources cover invalid parameter/result forms, generic,
default/rest and duplicate setters, receiver use, accessor/field/method
collisions, getter/setter type mismatches, write-only reads/calls, wrong argument
types, runtime property keys, updates without getters, writes without setters,
lexical/TDZ/capture qualifier conflicts, nested getter-result writes and invalid
logical/numeric operations. The **65 static declaration** boundary also rejects.
The older instance/static-getter rejection corpora now reject invalid setter
parameter lists instead of the newly accepted plain declarations.

The compiler-memory matrix contains **38 sources: 11 accepted / 27 rejected**.
ASan/UBSan and full Valgrind compare its KIR/diagnostics byte-for-byte with the
ordinary compiler. A separate KIR ownership rejection ensures a consumed setter
argument cannot be reused; invalid programs are not compiled or executed as
native applications.

## Static and runtime memory checks

An unmodified release build of the current committed Kenbi source checks
**215 frontend translation units / 683 reported function-name entries** before
compilation. Ownership, bounds and initialization are file-wide on all units,
with no findings/vouches or disabled mandatory axes. Mandatory positive controls
run first. The frontend reports **0 modeled memory functions / 0 verified**;
those counters do not count every operation checked by the file-wide axes.
Optional lock/tagged-union axes remain off for this increment.

Native fixture bodies and generated applications are checked separately before
compilation. ASan disables leak detection; full Valgrind treats all leak kinds
as errors with exit code 99. Sanitized binaries use non-PIE/DWARF4. LSan runtime
positive-control skips are not credited as leak-free evidence. No concurrency,
new TSan, cross-platform execution, freestanding or WCET claim is made.

## Recorded results

All **9 new top-level groups pass across focused batches**. The final C++
reference group passes in **158.301 seconds**, and the final shape/compiler-memory
selection passes in **527.029 seconds**. The latter validates all **38 compiler
inputs under ASan/UBSan and full Valgrind** with byte-identical ordinary
output/diagnostics. Other passing groups cover the Go effect/error matrices,
CLI, separate library and KIR ownership rejection.

The broader selection includes **16 legacy groups**: **15 pass**, including
**30 existing getter compiler inputs** under memory instrumentation. One legacy
instance-setter group remains blocked at its bounded-owner case, as described
below. This is focused verification across recorded batches, not an all-green
25-group batch or a whole-repository regression.

Capability-report checks pass in **17.532 seconds**.

The public CLI example separately passes direct Kenbi checks on **32 reported
function-name entries**, with all three mandatory axes file-wide and no
findings/vouches. Its **8 modeled memory functions are all verified**. Clang O2,
ASan/UBSan and full Valgrind return **42**. Memcheck reports **0 errors**, **0
bytes / 0 blocks at exit**, **2 allocations / 2 frees** and **76,800 total
allocated bytes**, including runtime/library activity.

The capability-report, source compiler, source CLI and public CLI package
checks pass. CMake configuration and Clang syntax checks pass; this is not a
separate full CMake build. Full Go vet reports the existing two oversized-shift
reference diagnostics and one parallel-loop self-assignment diagnostic. The
remaining analyzers pass with `shift` and `assign` disabled; this is not an
unqualified full-vet pass. Mandatory Kenbi axes remain enabled.

The existing bounded-owner instance-setter regression is blocked by a
[confirmed dependent-size Kenbi false positive](kenbi-bounded-copy-size.md).
That application is not compiled after the static rejection, and the failed
regression is not counted as a pass or converted to a skip.

## Progress accounting

The selected correspondence inventory remains **6 supported / 24 partial / 7
pending**, or **30/37 usable low-level rows (81.1%)** and **6/37 fully supported**.
High-level rows stay **0 supported / 18 partial**. The independent mixed source
plan stays **2 supported / 46 partial / 0 pending**, or **48/48 usable goals**.

Catalog version **4**, row IDs/acceptance goals and goal fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`
are retained. This extends existing classes/functions/automatic-ownership rows;
these counts are not whole-language completion or exhaustive C++ API coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ClassStaticSetter.*|ClassStaticGetters.*|ClassStatic(Differential|Syntax|Rejections|Lowering|Limits)|ClassSetter(Shapes|Rejections)|SetterUpdateShapes)$' \
  -count=1 -v -timeout=40m
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
go vet -buildvcs=false ./tools/coverage-report ./internal/cppfrontendtest
# Remaining analyzers after reviewing the three existing reference diagnostics:
go vet -buildvcs=false -shift=false -assign=false ./tools/coverage-report ./internal/cppfrontendtest
```

## Source provenance

Digests hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend paths are relative to `frontend/cpp`, KIR paths to `kir`, checker paths
to its package, and test/example/fixture paths to the project. Inventories are
not executed test counts or an attestation of the whole repository.
The unmodified checker snapshot matches committed revision
`a49cbe577c1978b852b45ef1fa454fc3983b1eef`.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 392 | `16795522a7c3e892edc95c30ff020ace611c80ec52aac24f36336636759d27dd` |
| KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New static setter tests and public example | 6 | `58d4d4eb9573781cf38f82ac6f3c499bbfb41cce781c4afe4ce6cef72c522944` |
| Updated legacy rejection corpora | 2 | `850b0067b859a9fa6654df0a1b7aca392e9058cfb6fc5a7dc427d0548d43d7bd` |
| Reviewed native enum trace fixture | 1 | `e3b70ac67850294c709946f25ef96575c31fe65f94827feff8e9b9b8163df5ab` |
| Checker sources | 22 | `e6760b48491aa3f27c43d56dd4594f622d9a5dd26aa6b2708f34a4ce2645e000` |
| Checker release executable | — | `7aa5c13b37648fdd795c9acc0c55874302f3b694046118746b3991bc7bbb0949` |
| Ordinary frontend executable | — | `0feeb315073f3d6d27af979ad542e2e22e05696991abeac8850b1ae4e78d3b5a` |

Tools: Linux x86_64, Nim **2.2.10**, Clang **14.0.0**, GCC **11.4.0**,
Go **1.26.10**, Valgrind **3.18.1**.

## Remaining scope

Mutable/runtime static fields, generic/default/rest setters, expression-valued
updates, arbitrary property keys, constructor first-initialization group
composition, dependency class declarations and public native
class/property ABI remain separate work. Existing escaping-error signature,
resource/argument and native contract limits remain in force.

## Temporary artifact cleanup

After every process completed, the task-specific temporary directory was removed,
including copied checker/dependency sources, caches, snapshots, binaries, CMake
configuration, static-only reproduction and raw logs. It contained **3,566
files / 277 directories**, occupying **573,526,016 allocated bytes
(546.96 MiB)** across unique filesystem inodes, including
directories. Logical non-directory size was **559,716,660 bytes**. Unrelated
temporary files were retained. Source tests, examples, the static reproduction
in its report and these verification records remain in the project.
