# Native scalar conversion verification

Date: 2026-11-20.

The [native scalar conversion contract](../cpp-native-scalar-conversions.md)
extends named C++ member imports to bool, eight fixed-width integers, float and
double. KIR requires one receiver, the exact scalar result and no explicit
template arguments. Clang target probes normalize actual typedef/alias result
types; namespace separators inside a conversion target do not split its owner.
Native C++ still checks the exact member-pointer signature and qualifiers.

## Behavioral workloads

The primary matrix compares **512 inputs × 17 complete values** with handwritten
Go and a handwritten C++ program using direct native casts. Observations cover
all eleven target types, signed extension/narrowing, the complete 32/64-bit
floating representations, const/mutable lvalue selection, mutable/const rvalue
selection and resource liveness/creation/release. Three logical native resources
are created/released per evaluation, with zero live owners after scope exit.
Optimizers may elide their physical payload allocations.
Readonly and mutable source helpers retain inferred borrow modes. Direct C++
rvalue casts and language-consuming wrappers may destroy storage at different
scope boundaries; the test compares completed values/lifetime totals, not an
identical internal move schedule.

The fixture header is imported without forwarding functions. Discovery through
a public class alias is repeated and its catalogs compared byte-for-byte.
Canonical KIR encode/decode retains the target names and inferred ownership.
The public binding-tool invocation also generates and signature-checks its
catalog successfully.

A direct C++20 `std::chrono::month` matrix compares **512 inputs × 2 complete
values** against Go, covering all twelve valid months. It binds the actual
`operator unsigned()` through the target's canonical `u32` type, without a
custom header or forwarding function. The public CLI example returns **42**.
A separate library exposes nonthrowing scalar C++ and selected C ABI wrappers
to a separately compiled C++ client; **512 inputs × 2 complete values** compare
with Go. Native owner types remain private to the implementation.

Six invalid source cases reject mutable calls on readonly bindings, use after
either consuming qualifier, escaping native callable values, wrong arities and
wrong receiver types. Four actual declaration selections reject throwing,
deleted, private and absent conversion members. No invalid application or
intentional native crash is executed.

## Contracts and static checks

KIR tests cover **11 targets × 2 receiver constness forms × 3 ref qualifiers =
66 signature/transport combinations**. Malformed result, parameter, operation
and template contracts reject. Conversion names cannot become free operators,
native type names or arbitrary C++ expressions. Synthetic Clang inventories
exercise target-dependent `long`/`long long` aliases and reject mismatched
target selections.

A fresh release build of unmodified committed Kenbi
**958123ebd1fb00a36d8069c25250a3ba2eb01f57** checks native code before compilation.
This commit changes documentation relative to the preceding recorded checker;
its implementation-source inventory is unchanged. Static positive controls
reject, and all **218 frontend translation units / 692 reported function-name
entries** have ownership, bounds and initialization in file mode without
findings or unsafe vouches. Frontend modeled-memory counters remain **0**; they
do not count every operation checked by file-wide axes.

The new native header separately reports **18 function-name entries** and
**18 modeled / 18 green / 18 verified / 18 adopted / 0 red**, with all mandatory
axes in file mode and no findings/vouches. Native fixtures and generated
programs are checked again by their runtime harnesses before compilation.
Standard-library contracts remain explicit trusted boundaries; matching a
declaration is not proof of a whole library implementation.

## Native memory modes

Matrices use Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind. Separate library/client tests use Clang O0/O2, ASan/UBSan and full
Valgrind. Instrumented binaries are non-PIE/DWARF4; ASan leak detection is
disabled. Valgrind checks all leak kinds with error exit 99. LSan controls that
report ptrace incompatibility skip without leak-free credit.

The C++ frontend source and its KIR wire schema are unchanged. This feature
changes Go validation/import discovery and exercises generated native code;
no new sanitizer build of the unchanged C++ frontend is claimed.

## Recorded execution

**20 distinct native top-level groups have passing results: 6 new conversion
groups and 14 existing operator/free-operator/receiver groups.** The initial
20-group batch takes **475.205 seconds**, passing 19 groups. Its standard-library
fixture incorrectly selected `weekday`, which has no scalar conversion member;
Kenbi rejects the generated signature before compilation. After checking the
actual standard header and selecting `month`, the focused repeat passes in
**116.622 seconds**. Production conversion validation/discovery code needs no
change for this fixture correction. Repeated static gates retain all mandatory
file-wide axes and no vouches.

The primary **512 × 17 = 8,704 complete values per native mode** agree with
Go and direct native C++ casts. The standard month matrix, public CLI case,
separate library/client checks and all completed native modes pass without
sanitizer/Valgrind findings. LSan remains a controlled environment skip.

The pinned-checker KIR native/foreign regression passes **63 top-level groups
in 18.943 seconds**. The full import/discovery package passes in **48.504
seconds**; source compiler, source CLI and public CLI checks pass with caching
disabled. Final capability-report checks pass in **17.303 seconds**. Source
coverage records actual discovery bridge files separately from backend-only
implementation paths; catalog totals and acceptance goals are unchanged.

An additional public example audit reports **35 function-name entries** and
**6 modeled / 6 green / 6 verified / 6 adopted / 0 red**, all mandatory axes
in file mode, without findings/vouches. Clang O0/O2 and ASan/UBSan O0/O2 return
**42**. Full Valgrind O0 reports **0 errors**, **0 bytes / 0 blocks at exit**,
**3 allocations / 3 frees / 76,808 allocated bytes**. O2 reports **0 errors**,
**0 bytes / 0 blocks**, **2 allocations / 2 frees / 76,800 allocated bytes**.
The additional O0 check retains a real native payload allocation that the
optimized example elides. Counts include runtime/I/O activity and are not a
per-object cost or performance benchmark.

Full Go vet reports the same two existing oversized-shift reference warnings
and one parallel-loop self-assignment warning. The remaining analyzers pass
with `shift`/`assign` disabled; this is not an unqualified full-vet pass. No
Kenbi memory axis is disabled. Verification is focused, not a full repository
regression or a cross-platform claim.

## Progress and remaining scope

Catalog 4 retains all row IDs and acceptance goals. Low-level rows remain
**6 supported / 24 partial / 7 pending**, **30/37 usable (81.1%)**; high-level
rows remain **0 supported / 18 partial**. The original source plan remains
**2 supported / 46 partial / 0 pending**, **48/48 usable**. These are separate
selected inventories, not whole-language completion percentages. This extends
existing native-class/operator/import/ownership scopes.

Implicit source coercion, arbitrary conversion targets, native pointer/reference
results, volatile receivers, `long double` and conversion-template selection
remain separate work. No freestanding, concurrency, WCET or performance claim
is added.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendNativeScalarConversion.*$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, binding-driver and checker paths are relative to their respective
source/package directories; test/example paths are relative to the project.
These are scoped source inventories, not a whole-repository attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 305 | `95b83a4e34593db7b179746d525209f925d1bdbfb93a186d66f186e67e01173b` |
| Native import/discovery Go implementation | 21 | `b3ddab9b31f6372459cc25d597ab0a534ad9d6dab7f2b710416121764401301c` |
| New/updated tests and public example | 13 | `f0516fd4e984d1c3b1416ccc1cd65c2f37201cb5d79354767661addae7d99307` |
| Committed checker sources | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `05e7456efff4547a85bff0ff49c932fbff43678d8a0b24e8ab36d782694beeda` |

The checker snapshot matches all 22 files of its recorded commit byte-for-byte.
The ordinary frontend snapshot still matches all 397 C++ source/header digests.
No checkout of a sibling project's working files is used as the checker build.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including checker/dependency copies, caches, snapshots, binaries,
generated catalogs/C++ and raw logs. It contained **3,677 files / 272
directories**, occupying **433,188,864 allocated bytes (413.12 MiB)** across
unique filesystem inodes, including directories. Logical non-directory size
was **418,935,932 bytes**. Unrelated temporary files were retained; tests,
public examples and this record remain in the project.
