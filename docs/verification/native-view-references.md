# Native string-view reference verification

Date: 2026-11-21.

## Scope and semantics

[View reference adapters](../cpp-native-view-references.md) add four explicit
mutable/const lvalue/rvalue `std::string_view` result projections, all requiring
`until-copy`. They also add mutable/const view rvalue inputs to the owning-string
boundary, bringing its native input modes to eight.

The adapter copies the descriptor in the same full expression as the native
call, before a transient view argument dies. It then copies the descriptor's
byte range while owning wrapper snapshots or native backing storage remain live.
Default empty views are guarded before reading a possibly null data pointer.
Native result kind, constness and input category remain explicit and checked
by native pointer signatures or constructor traits. No persistent source view,
reference variable, allocator, refcount or manual release API is added.

Const-view-reference inputs now explicitly cast their temporary descriptor to
`const std::string_view&`, and constructor traits use that same category. A
constructor overload accepting `std::string_view&&` cannot silently win a
selection intended for a const lvalue reference. Rvalue inputs can change the
independent descriptor without changing caller bytes. Native owner consumption
remains separate from result-reference categories.

## Differential workloads

The [native API](../../examples/native-view-references/api.hpp) and
[35-function selection plan](../../examples/native-view-references/selections.json)
cover constructors with all three reference-input categories, native methods,
consuming receivers, owner-argument calls, ordinary free functions, static/global
results, transient descriptor echoes and byte-prefix removal. Native owners
copy their input bytes into independent storage; they do not retain temporary
view objects or snapshot addresses.

The primary matrix compares **512 pairs × 31 complete values = 15,872 values
per execution mode** against handwritten Go and direct C++: **25 full strings
and six native counters**. It checks snapshots after native writes, copied
results after consuming/releasing owners, four native view-reference categories,
view temporaries, source bytes after descriptor mutation, static/global storage
cleared after copying, and all four reference categories of default null views.
Owners finish **0 live / 4 created / 4 released**, with exact constructor counts
**2 const-reference / 1 mutable-rvalue / 1 const-rvalue** per input. The counters
expose a wrong constructor category even when resulting bytes would be identical.

Inputs include empty strings, NUL, invalid UTF-8, UTF-8 text, 15/16/31/32-byte
boundaries, randomized bytes and a 1026-byte payload. Joined strings reach
2052 bytes. Prefix removal uses byte semantics; Go independently uses `x[1:]`
only for nonempty strings. Hex encoding compares full contents rather than
lengths or checksums.

The standard-library matrix invokes actual `std::string_view::operator=` through
an exact native member pointer returning `std::string_view&`. A reviewed factory
supplies globally backed descriptors; it does not forward the assignment method.
Native descriptor owners leave scope before backing storage is cleared. Each of
**512 rows × three complete strings** checks the assigned bytes, an empty
assignment and unchanged source input, including binary/heap-sized payloads.
This uses a reviewed backing-storage precondition, not general lifetime proof
for arbitrary views.

The [CLI source](../../examples/native-view-references/main.kirsrc) retains a
snapshot across native write/consumption and uses a transient rvalue view echo.
Separate C++ library/client compilation compares **512 full binary-string round
trips and 512 scalar C ABI results** with Go. Public headers exclude native
`view_refs::` identities, owner wrappers and private `api.hpp` dependencies.

Seven invalid source cases reject readonly mutation, use after consuming
receivers/arguments, incompatible input types and escaping native callables.
Twelve declaration cases reject wrong reference categories/constness, a value
view projection on a reference, generic string-copy modes on view references,
wrong/wide types, throwing functions, mutable/volatile input views and omitted
projections. Invalid native applications and intentional native crashes are
not executed.

## Static and transport checks

KIR tests cover **four result categories × ordinary/native call forms = eight
transport/emission cases**, required lifetimes and owning byte materialization.
Three constructor-input cases verify exact argument categories and const casts.
Synthetic discovery covers four result categories in both global and member
forms. Existing string-input discovery now admits view rvalues; mutable lvalue
and volatile view references remain negative cases.

A fresh release build of committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** gates native compilation. Static
positive controls detect double release, unchecked indexing and uninitialised
use without executing those invalid programs. All **218 frontend translation
units / 692 reported function-name entries** have ownership, bounds and
initialisation in file mode, no findings and no unsafe vouches. Frontend
modeled-memory counters remain **0**, not a count of all operations examined
by file-wide checks.

The native header reports **39 function-name entries**, **16 modeled / 16 green /
16 verified / 16 adopted / 0 red**, all three mandatory axes file-wide and no
findings/vouches. Generated programs and native reference drivers are checked
before compilation. No checker patch, mandatory-axis disable or unsafe vouch
is introduced.

Nonescape and until-copy remain reviewed external promises. The adapter cannot
repair a reference already dangling inside the callee or prove arbitrary library
backing-storage protocols. Native noexcept declarations do not prove allocation
success or provide recoverable OOM handling. This record adds no freestanding,
concurrency, WCET or performance guarantee.

## Native execution matrix

The combined invocation passes **19 top-level groups in 583.126 seconds**:
six new view-reference groups, six existing string-argument groups, six existing
ownerless-value groups and the whole-frontend checker summary. No native group
fails. This includes the fresh checker gate and one ordinary frontend build.

The primary comparison passes Clang O0/UBSan, Clang O2/UBSan, GCC/UBSan,
ASan/UBSan O0/O2 and full Valgrind O0/O2 without findings in **24.07 seconds**.
All **15,872 complete values per mode** match Go and native C++. The actual
standard-library assignment matrix passes the same working modes in **11.44
seconds**. Separate library/client compilation passes Clang O0/O2, ASan/UBSan
and full Valgrind in **11.36 seconds**. LSan positive controls report ptrace
incompatibility and skip, without leak-free credit.

Existing string-argument and ordinary free-value matrices retain their full
Go/native C++ agreement. They are regression checks, not credited as additional
new view API coverage. No full repository regression is claimed.

## Public CLI memory evidence

The generated public program passes a separate pre-compilation Kenbi gate:
**47 function-name entries**, **6 modeled / 6 green / 6 verified / 6 adopted /
0 red**, all three mandatory axes file-wide and no findings/vouches. Clang
O0/O2 and ASan/UBSan O0/O2 each print **42**.

Full Valgrind at both O0 and O2 reports **0 errors**, **0 bytes / 0 blocks at
exit**, **3 allocations / 3 frees / 76,848 allocated bytes**. Both retain a real
48-byte native owner payload allocation. This short source uses small-string
storage; larger byte backing allocations are exercised by the primary,
standard-library and separate-client matrices. Totals include runtime/I/O
activity and are not per-object costs or performance measurements.

Binaries use non-PIE/DWARF4. ASan leak detection is disabled; Valgrind checks
all leak kinds with error exit 99. No new instrumented frontend build is claimed:
all 397 frontend C++ sources/headers are unchanged. Generated programs and native
clients are instrumented in their stated modes.

## Go checks and progress

The final KIR native/foreign regression passes **145 top-level groups in 47.201
seconds**. An earlier constructor-unit setup retained an incompatible numeric
call after changing that test constructor's input to string. The unused fixture
entry is corrected; the targeted constructor group and final full native/foreign
KIR selection pass. Native declarations and validation requirements are not
weakened. New view references are also recognized by the shared reference-lifetime
lookup; valid serialized result lifetimes remain explicit.

Full native import/discovery tests pass in **97.441 seconds**. Source compiler,
source CLI, binding CLI and public CLI checks pass. Capability report tests pass
in **20.870 seconds** after both reports are regenerated. Former negative
expectations for view rvalue inputs are replaced by positive admission; mutable
lvalue view input remains rejected.

Full Go vet retains three pre-existing warnings: two oversized-shift reference
expressions and one parallel-loop self-assignment. Remaining analyzers pass with
only `shift`/`assign` disabled. This is not an unqualified full-vet pass; all
mandatory Kenbi axes remain enabled.

Correspondence catalog **4** retains row IDs, goals and fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`.
Low-level correspondence remains **6 supported / 24 partial / 7 pending**,
**30/37 usable (81.1%)**. High-level correspondence remains **0 supported /
18 partial**. The original source plan remains **2 supported / 46 partial /
0 pending**, **48/48 usable**. These are selected inventories, not whole-C++ or
whole-language completion. This expands usable view boundaries without promoting
persistent source references or views.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeViewReferences.*|NativeStringArguments.*|NativeFreeValueCalls.*|Kenbi)$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|Foreign.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their source directories;
selected test/example paths are project-relative. The 18-file workload inventory
includes shared input/byte-codec files and updated string-input rejection cases.
These are scoped inventories, not a whole-project attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 312 | `d954dc3898401bf561c82c4cd4c6967e58b00d39b193eb224849e7d0ebdc27ab` |
| Native import/discovery Go implementation | 26 | `49ec94426394fb31267c03dfd5ed860f8e0de139f475761be15354b56ef653be` |
| Selected tests and public example | 18 | `3024f54c1b925c54758dbe1304215ddb6d8c46b0e2c1b76d9c64a5436989fbdf` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `f3f83bcdc238fbe41cd8ad64849c2bcf7fb310ecdf7510f630129795ab3f4f38` |

The ordinary frontend snapshot matches all 397 source/header hashes. All 22
checker implementation files match the recorded committed source byte-for-byte.
No sibling working-tree implementation is used for the build. The frontend C++
implementation and KIR wire schema are unchanged.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including committed checker/dependency copies, caches, the ordinary
frontend snapshot, generated catalogs/C++, native binaries and raw logs. It
contained **3,722 files / 271 directories**, occupying **405,258,240
allocated bytes (386.48 MiB)** across unique filesystem inodes,
including directories. Logical non-directory size was **390,888,769 bytes**.
Unrelated temporary files were retained. Public examples, tests and this
verification record remain in the project.
