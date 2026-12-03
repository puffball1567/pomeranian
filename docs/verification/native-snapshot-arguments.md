# Native scalar and fixed-array rvalue argument verification

Date: 2026-11-21.

## Scope and semantics

[Native snapshot arguments](../cpp-native-snapshot-arguments.md) add explicit
`rvalue-ref` and `const-rvalue-ref` input modes for bool, eight fixed-width
integer types, IEEE binary32/binary64, nominal native enums and bounded fixed
arrays. The existing value and const-lvalue-reference modes are retained.
Constructors, instance methods, static factories and native-owner free
functions use exact C++ reference categories. Ordinary ownerless foreign calls
retain their separate accepted profiles.

Every source scalar or array enters an independent wrapper-local value.
Native mutable-rvalue calls can overwrite that snapshot without changing or
consuming the source argument. Native owner rvalue parameters keep their
separate source-consuming behavior. No source reference variable, writeback,
allocator, refcount or manual release operation is added. Array rank/extent/
leaf budgets and unsupported leaf types remain unchanged. Alias resolution
retains declaration scope, const aliases and reference aliases.

## Differential workloads

The [native API](../../examples/native-snapshot-arguments/api.hpp) and
[selection plan](../../examples/native-snapshot-arguments/selections.json) cover
both rvalue categories across all eleven scalar types and one scoped enum,
three-element arrays of every leaf type, nested arrays and zero-length arrays.
Mutable overloads clear the argument after copying the observed value. Both
scalar and array inputs are reused afterward in source code. Constructors,
static factories and free functions also distinguish mutable/const categories.

The primary matrix compares **512 pairs × 175 complete values = 89,600 values
per execution mode** against handwritten Go and direct C++. Each row contains
**170 complete integer/bit-encoded values and five native counters**. It checks
full array contents, source values after native mutation, constructor/factory
inputs, native free calls and exact overload counters. Owners finish with
**0 live / 4 created / 4 released / 29 mutable-rvalue calls / 29 const-rvalue
calls** per row. No checksum substitutes for full-value comparisons.

Inputs combine explicit integer and floating representation boundaries with
fixed-seed random 64-bit words. Floating inputs are built and observed with
bit casts: signed zero, subnormals, infinities, signaling/quiet NaN encodings
and random payloads cross the adapter without added arithmetic or normalization.
The direct C++ baseline compares encoded integer words, avoiding NaN equality.
This tests transport; arbitrary external floating computations retain their
own semantics. Enum inputs cycle the four declared values.

The standard-library matrix uses actual engaged
`std::optional<std::array<int64_t,3>>` constructors with both new input modes.
Four reference-result categories copy before reset or release. Each of
**512 rows × 27 complete words** checks eight returned arrays and the original
three-element input. The native standard methods have no forwarding shim;
engagement remains a reviewed precondition rather than inferred typestate.

The [public CLI source](../../examples/native-snapshot-arguments/main.kirsrc)
constructs native owners with both input categories, calls mutable/const
rvalue array methods and retains its original input. Separate C++ library/client
compilation compares **512 rows × four words**: three public array results and
one scalar C ABI result, including wrapping unsigned arithmetic. Native owners
stay private to implementation code.

Seven invalid source cases reject readonly receivers, incompatible scalar/array
inputs and escaping callables. Ten declaration/selection cases reject wrong
passing modes, mutable/volatile references, throwing/deleted/private methods
and a missing nonescape promise. Invalid applications and intentional native
crashes are not executed.

KIR tests cover **15 type/shape profiles × two modes = 30 transport/emission
cases**, value ownership and invalid consumption/type/nonescape contracts.
Synthetic discovery covers eight valid scoped/const/reference/shape spellings,
nine unsupported inputs and two unselected reference results. The existing real
Clang class-discovery test now admits scalar rvalue input and retains a negative
case for unsupported long-double input.

## Static checks

A fresh release build of committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** gates native compilation.
Static positive controls detect double release, unchecked indexing and
uninitialised use without running those invalid programs. The whole frontend
checks **218 translation units / 692 reported function-name entries**, with
ownership, bounds and initialisation all in file mode, no findings and no
unsafe vouches. Frontend modeled-memory counters remain **0**; these are not
counts of all operations examined by file-wide checks.

The native header reports **24 function-name entries**, **68 modeled / 68 green /
68 verified / 68 adopted / 0 red**, all three mandatory axes file-wide and no
findings/vouches. Generated programs and native reference drivers are checked
before compilation. No checker implementation or mandatory axis is changed.

Trusted nonescape contracts remain reviewed external promises; they do not
repair a library that stores dangling snapshot addresses. Hosted native owners
still allocate through automatic native RAII. Native noexcept declarations do
not establish allocation success or recoverable OOM behavior. This record adds
no freestanding, concurrency, WCET or performance claim.

## Native execution matrix and corrections

The final primary matrix completes Clang O0/UBSan, Clang O2/UBSan,
GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2 without findings.
All **89,600 complete values per mode** match Go and direct C++ in
**20.17 seconds** for the group. The actual optional-array standard-library
matrix completes the same working modes in **9.03 seconds**. Separate
library/client compilation completes Clang O0/O2, ASan/UBSan and full Valgrind
in **11.72 seconds**. LSan positive controls report ptrace incompatibility and
skip, without leak-free credit.

The focused verification covers **19 distinct top-level groups**: six new
snapshot-argument groups, six existing string-argument groups, six existing
array-value groups and the whole-frontend checker summary. The initial batch
passes 17 groups in **530.033 seconds** and stops two before native execution:
a duplicate local name in the optional test source and an undeclared borrow
at the direct C++ baseline's free-function call. The source name is corrected
and the true `@borrows(owner)` contract is added. Header and direct-call probes
then pass with all mandatory axes intact and no unsafe vouch.

The two-group follow-up passes the standard-library comparison but the primary
comparison exits normally with a value mismatch. The fixture's enum seed
expression had expanded a sum as `x + y % 4`, while Go/native baselines used
`(x + y) % 4`. The compiler correctly preserved source precedence. The fixture
builder now parenthesizes substituted seed expressions; production lowering
and expected results are not changed to mask the mismatch. The final primary
invocation passes in **123.355 seconds**, including the repeated frontend gate
and reuse of the matching ordinary frontend snapshot. No invalid native crash
or memory-tool finding is involved in these corrections.

The final 19 distinct groups have no unresolved failure. Existing byte-string
and fixed-array comparisons retain their own full-value Go/C++ agreement;
they are regressions, not credited as additional new input categories. No full
repository regression or new instrumented frontend build is claimed.

## Public CLI memory evidence

The generated public program passes its own pre-compilation Kenbi gate:
**40 function-name entries**, **6 modeled / 6 green / 6 verified / 6 adopted /
0 red**, with ownership, bounds and initialisation file-wide and no
findings/vouches. Clang O0/O2 and ASan/UBSan O0/O2 each print **42**.

Full Valgrind reports **0 errors** and **0 bytes / 0 blocks at exit** at both
O0 and O2. O0 records **4 allocations / 4 frees / 76,816 allocated bytes**,
including two real eight-byte native owner payloads. O2 records **2 allocations /
2 frees / 76,800 allocated bytes**: the sample's native payload allocations
are optimized away. The O0 binary references native new/delete; the O2 binary
has no corresponding unresolved new/delete symbol. O2 is not credited with
checking heap operations that were eliminated. Totals include runtime/I/O
and are not per-object costs or performance measurements.

Binaries use non-PIE/DWARF4. ASan leak detection is disabled; Valgrind checks
all leak kinds with error exit 99. No new instrumented frontend build is claimed:
the 397 frontend C++ sources/headers are unchanged. Generated programs and
native clients are instrumented in their stated modes.

## Go checks and progress

KIR native/foreign/reference-copy regression passes **76 top-level groups in
18.515 seconds**. Full native import/discovery tests pass on the final source
in **91.683 seconds**. Source compiler, source CLI, binding CLI and public CLI
checks pass. Capability report tests pass in **19.430 seconds** after both
reports are regenerated. These are focused regressions, not a full repository
run.

The initial discovery run retains an obsolete scalar-rvalue rejection
expectation. That case is now a positive check of exact rvalue passing and
non-consuming scalar ownership; unsupported long-double input supplies the
negative case. The updated class group and the final full discovery package
pass. Raw catalog parameters can omit value ownership until KIR inference;
the test does not confuse that default with consumption.

Full Go vet retains three existing warnings: two oversized-shift reference
expressions and one parallel-loop self-assignment. Remaining analyzers pass
with only `shift` and `assign` disabled. This is not an unqualified full-vet
pass; all mandatory Kenbi axes remain enabled.

Correspondence catalog **4** retains its row IDs, goals and fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`.
Low-level correspondence remains **6 supported / 24 partial / 7 pending**,
**30/37 usable (81.1%)**. High-level correspondence remains **0 supported /
18 partial**. The original source plan remains **2 supported / 46 partial /
0 pending**, **48/48 usable**. These are selected inventories, not whole-C++
or whole-language completion. This extends usable native input categories;
it does not promote general source reference variables or mutable lvalue aliases.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeSnapshotArguments.*|NativeValueArray.*|NativeStringArguments.*|Kenbi)$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their source directories;
test/example paths are project-relative. The 15-file selected inventory includes
new scalar/array workloads, native source/plan, the KIR unit cases and updated
class-discovery expectations. These are scoped inventories, not a whole-repository
attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 309 | `f1df127abeb328117354ad1861f5b98f8cc7107631eacbbddbf4966f272848b9` |
| Native import/discovery Go implementation | 25 | `e8ef0f1b7eaa7071d7a7d6e1c9676f17f02a5dcfa64e36a50d57d77b040f57f3` |
| New/updated tests and public example | 15 | `7680ece7124d0168f06088ddb146f7c6d225172b0d5cffb82f59dea0e12dbc65` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `485fa77f7b987d361305554b48c48b4f3730f1830b5b69c973e2171793e8fef0` |

The ordinary frontend snapshot matches all 397 source/header hashes. The checker
release is built from the 22 committed files, byte-for-byte, without using the
sibling working-tree implementation. The frontend C++ implementation and KIR wire
schema are unchanged.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including committed checker/dependency copies, caches, the ordinary
frontend snapshot, generated catalogs/C++, native binaries and raw logs. It
contained **3,708 files / 270 directories**, occupying **487,247,872
allocated bytes (464.68 MiB)** across unique filesystem inodes,
including directories. Logical non-directory size was **472,944,269 bytes**.
Unrelated temporary files were retained. Public examples, tests and this
verification record remain in the project.
