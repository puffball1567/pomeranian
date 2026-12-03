# Abandoned constructor initialization verification

Date: 2026-11-20.

The [constructor recovery profile](../cpp-constructor-try-fields.md) accepts
fresh field writes in a handled guard that can only exit by throwing. The shared
control-flow exit set proves this syntactic property; ordinary constructor
lowering still checks types, scopes and initialization order. A dedicated
`class_initialization_exits.cpp` classifier retains only incoming field writes
from the abandoned branch. Fresh field facts cannot become successful-path or
handler inputs. The existing 4,096-retained-statement budget remains in force.
No KIR operation, throwing value-helper ABI or manual allocation API is added.

## Behavioral workloads

Both guard polarities compare **512 inputs × 10 complete uint64 values and
3 complete binary strings per polarity** with independent handwritten Go and
C++ implementations. Go uses status/code returns and lexical cleanup functions;
C++ uses typed exceptions, `std::unique_ptr`, RAII guards and ordinary class
members. Every numeric value and every string byte is compared directly, with
NUL and invalid UTF-8 preserved in hex output. Prefixes force heap-backed string
storage on both successful and partial throwing paths.

The workload covers a single observable condition call, fresh field reads and
writes before throwing, Box unwinding, branch/catch/constructor deferred work,
incoming field mutation retained across errors, handler reinitialization,
mutable catch codes and independent class/string/bound-method snapshots.
The normal trace is `1469`; the recovered trace is `1235869`. Fresh protected
members in the handwritten C++ model may remain alive until replacement; this
does not claim identical allocation schedules or native source-class identity.

Fourteen composition programs return **42** and cover both guard polarities,
different abandoned/successful field sets, owning locals, incoming writes,
whole-object reads after complete branch initialization, local switch/loop
updates, nested rethrows, recovered nested errors, local arrows, readonly first
writes and fixed-array field mutation. Twelve invalid source programs must exit
1 with diagnostics and no output: uninitialized/partial-object reads, wrong
types, unknown fields, escaped locals, handler reads of protected-only fields,
wrong throw types, compound-first writes, constructor completion, escaping
break/continue and missing successful initialization remain rejected.

The [public CLI example](../../examples/constructor-abandoned/main.kirsrc)
returns **42**, checks incoming mutation after recovery, long-string copy
independence and normal/recovered construction. A separate source library
imports a throwing validator and exposes nonthrowing C++ and selected scalar
C ABI wrappers to a separately compiled C++ client. **512 inputs × 2 complete
values** compare against Go, including writes performed before the imported
helper throws.

## Static and memory verification

A fresh release build of unmodified committed Kenbi
**a0f90062570f7eab42b2811fbd651d9f89800aa5** rejects static positive controls
before native compilation. All **218 frontend translation units / 692 reported
function-name entries** have ownership, bounds and initialization in file mode,
with no findings or unsafe vouches. Frontend modeled-memory counters are **0**;
these do not count all operations examined by file-wide checks. Generated
programs and the independent C++ model are also checked before compilation.

The separately audited CLI-generated example reports **40 function-name
entries**, all three mandatory axes in file mode, and **7 modeled / 7 green /
7 verified / 7 adopted / 0 red** memory functions. There are no findings,
trusted-frontier entries or unsafe vouches. Additional Clang O2 and ASan/UBSan
runs return **42**. Full Valgrind returns **42** with **0 errors**, **0 bytes /
0 blocks at exit**, **16 allocations / 16 frees** and **78,115 total allocated
bytes**, including exception/runtime and library activity. These are workload
totals, not per-object costs or a performance benchmark.

The compiler-memory corpus contains **28 source inputs: 16 accepted / 12
rejected**. ASan/UBSan and full Valgrind compare outputs/diagnostics byte-for-byte
with the ordinary frontend. Rejection cases are compiler inputs; invalid
applications and intentional native crashes are not executed.

Native matrices use Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and
full Valgrind. The separate library/client matrix uses Clang O0/O2, ASan/UBSan
and full Valgrind. Instrumented binaries are non-PIE/DWARF4, with ASan leak
detection disabled. Valgrind checks all leak kinds and exits 99 on an error.
LSan controls reporting ptrace incompatibility skip without leak-free credit.

## Recorded execution

The focused batch passes **47 top-level groups in 1,080.965 seconds**:
**6 new abandoned-initialization groups and 41 existing groups**. Existing
coverage includes constructor catch, normal/recovered field joins, both guard
polarities, full binary strings, observable cleanup order, continuation,
completion, initialized-field updates, control/leaves/switches, retained
switch/defer effects, source-error control/modules/differential behavior and
their selected rejection corpora. This is not a full repository regression.

The **28-input compiler corpus** passes ASan/UBSan in **251.47 seconds**,
including the instrumented frontend build, and full Valgrind in **44.35
seconds**. Output/diagnostics match the ordinary frontend byte-for-byte. All
new source/reference matrices, fourteen composition programs, the CLI example
and separate library/client tests pass their completed native modes, without
sanitizer or Valgrind findings. LSan remains an environment-control skip.

The capability-report, source-compiler, source-CLI and public-CLI packages pass
with caching disabled; capability-report tests take **21.577 seconds**. Full
Go vet reports the same three existing reference diagnostics: two oversized
shifts and one parallel-loop self-assignment. The remaining analyzers pass with
`shift`/`assign` disabled. This is not an unqualified full-vet pass; mandatory
Kenbi ownership/bounds/initialization axes remain enabled.

## Progress and boundaries

Catalog 4 retains its row IDs and acceptance goals. Low-level correspondence
remains **6 supported / 24 partial / 7 pending**, **30/37 usable (81.1%)**.
High-level correspondence remains **0 supported / 18 partial**; the original
source plan remains **2 supported / 46 partial / 0 pending**, **48/48 usable**.
These are separate work lists, not whole-language completion. This extends
existing constructor, error, conditional and automatic-management scopes.

The classifier requires syntactic throw-only exits; a throwing `void` call
alone does not establish nonreturning behavior. General exceptional field/owner
fixpoints, escaping value-helper errors, exceptional outer-owner transfers,
native class identity, arbitrary error types, finally and native exception
translation remain separate work. No freestanding, WCET or performance claim
is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendConstructorAbandoned.*$' -count=1 -v -timeout=35m
go test -buildvcs=false -count=1 ./tools/coverage-report ./internal/sourcecompiler \
  ./internal/sourcecli ./tools/hakuryu
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend/manifest and KIR paths are relative to their source directories, checker
paths to its committed package snapshot, and test/example paths to the project.
These are scoped inventories, not a whole-repository attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| Frontend CMake manifest | 1 | `26075eb321ba46aab1858a17526641514d78ade9d88cbd2da5f99df0252222b7` |
| Unchanged KIR Go implementation | 304 | `222d0718bd97ce624cb0e4d0f20ce1ff8eb6dd2d397c3e8857bc56febb7672fc` |
| New tests and public example | 7 | `5a2f856ee16d54a94503a2c3ec38bc8ccddb44d6debcedc369389ee19915fa64` |
| Committed checker sources | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `6d04f0b20492f984ba1554b3aca471701057d2bc68c24dbd1b9815763d0e87ae` |

The checker snapshot matches all 22 files at the recorded commit byte-for-byte.
The ordinary frontend snapshot matches all 397 source/header digests after the
build. Instrumented frontend builds remain separate.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, caches, snapshots, binaries,
generated sources and raw logs. It contained **3,446 files / 269 directories**,
occupying **260,702,208 allocated bytes (248.62 MiB)** across unique filesystem
inodes, including directories. Logical non-directory size was **247,339,138
bytes**. Unrelated temporary files were retained; source tests, the public
example and this record remain in the project.
