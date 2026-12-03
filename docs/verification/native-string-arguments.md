# Native string argument verification

Date: 2026-11-21.

## Scope and semantics

[Native string adapters](../cpp-native-strings.md) now include three more exact
input categories: `std::string&&` (`string-rvalue-ref`), `const std::string&&`
(`string-const-rvalue-ref`) and `const std::string_view&`
(`string-view-const-ref`). These extend the existing value, const string
reference and by-value view modes to **six native string input modes**.

A source string enters an independent owning wrapper snapshot. Native moves
can consume that snapshot without changing the caller's string. Const rvalue
binding preserves the native const category; it does not manufacture a move
from a const value. The view reference binds a temporary length-delimited view
for the full native call. Neither the view object nor its storage may escape.
Returned references/views are copied before input snapshots or owners are
released. Native owner rvalue arguments retain their separate source-consuming
semantics. There is no new source reference type, allocator, reference count
or user release operation.

Clang discovery preserves target canonical string identity, scoped aliases and
const aliases. Explicit passing selections distinguish native overloads with
identical source `string` parameters. Constructor traits use the actual argument
category; member and free calls retain exact native pointer signatures.
Ownerless foreign functions retain their separate accepted profiles.

## Differential workloads

The [public native header](../../examples/native-string-arguments/api.hpp) has
three-way overloads for constructors, instance methods, static factories and
native-owner free functions. The source matrix performs native writes, copies
returned references/views, reuses source input variables and releases all
owners before observing resource counters.

Each execution mode compares **512 input pairs × 25 complete values = 12,800
values** against handwritten Go and direct C++: **18 full byte strings, one
boolean and six native counters**. Those counters are **0 live / 6 created /
6 released / 5 mutable-rvalue / 5 const-rvalue / 5 const-view calls** per input.
The category counters verify selected overloads, independently of identical
string results. Inputs include empty strings, NUL, invalid UTF-8, UTF-8 text,
15/16/31/32-byte boundaries, randomized bytes and a 1026-byte payload. Joined
values reach 2052 bytes. Hex encoding compares complete contents rather than
lengths or checksums. Returned copies remain valid after subsequent native
writes and owner destruction.

The standard-library matrix invokes actual `std::optional<std::string>`
construction through the new string-rvalue input mode, followed by four native
reference-result categories. It compares **512 pairs × 4 complete strings**
with Go and direct C++, including copies that survive reset or owner release.
No forwarding implementation supplies those standard methods. Engagement is a
reviewed precondition, not inferred typestate safety.

The [CLI example](../../examples/native-string-arguments/main.kirsrc) exercises
all three new inputs and retained source contents. Separate library/client
compilation compares **512 complete binary string round trips and 512 scalar
C ABI results** with Go. Native owners remain private; public C++ signatures
use owning strings and the C ABI remains scalar.

Eight invalid source cases cover readonly receiver mutation, incompatible input
types and escaping native callables. Thirteen declaration/selection cases
cover incompatible input modes, mutable string/view references, rvalue view
references, throwing/deleted/private methods and a missing nonescape promise.
Invalid native applications and intentional native crashes are not executed.

KIR argument emission covers all six modes. Synthetic discovery covers eleven
accepted spellings, including const/scoped/reference aliases and trailing
const, eleven unsupported input spellings and two unselected reference results.
Existing string result-copy behavior and trivial fixed-array admission remain
unchanged; arrays of owning strings are not admitted as trivial native values.

## Static checks

A fresh release build of committed Kenbi
**27302672ae9048856e64bd6052a6d3ef107825ec** gates native compilation.
Positive controls detect double release, an unchecked index and uninitialised
use without executing those invalid programs. The whole frontend gate checks
**218 translation units / 692 reported function-name entries**, with ownership,
bounds and initialisation all in file mode, no findings and no unsafe vouches.
Modeled-memory counters are **0** for the frontend; this does not mean those
file-wide checks are disabled.

The native header reports **19 function-name entries**, **22 modeled / 22 green /
22 verified / 22 adopted / 0 red**, with all three mandatory axes file-wide and
no findings/vouches. RAII native-owner references use Kenbi's automatic binding
rules. Redundant name-bound annotations are not required to declare those
reference parameters borrowed. Generated programs and native reference drivers
are checked before compilation. No checker implementation or mandatory axis is
changed.

Nonescape and until-copy selections remain reviewed external promises. They do
not repair dangling references or prove arbitrary external implementations.
Hosted string copying can allocate; native noexcept declarations do not establish
allocation success or provide recoverable OOM behavior. This record adds no
freestanding, concurrency, WCET or performance claim.

## Native execution and memory evidence

The new primary comparison completes Clang O0/UBSan, Clang O2/UBSan,
GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2 without findings.
All **12,800 values per mode** match Go and native C++ in **23.34 seconds**
for the group. The standard-library comparison completes the same working
modes in **14.71 seconds**. Separate library/client compilation completes
Clang O0/O2, ASan/UBSan and full Valgrind in **12.23 seconds**.
LSan positive controls report ptrace incompatibility and skip; they are not
credited as leak-free executions.

The generated public CLI program also passes a separate pre-compilation
Kenbi gate: **48 function-name entries**, **6 modeled / 6 green / 6 verified /
6 adopted / 0 red**, all three mandatory axes file-wide, no findings/vouches.
Clang O0/O2 and ASan/UBSan O0/O2 each print **42**. Full Valgrind at both O0
and O2 reports **0 errors**, **0 bytes / 0 blocks at exit**, **5 allocations /
5 frees / 76,896 allocated bytes**. Both preserve three real 32-byte owner
payload allocations. This short CLI source uses small-string storage; the
binary-string matrices exercise larger string backing allocations. Totals
include runtime/I/O and are not per-object costs or performance measurements.

Binaries use non-PIE/DWARF4. ASan leak detection is disabled; Valgrind checks
all leak kinds with error exit 99. No new instrumented frontend build is claimed:
all 397 frontend C++ sources/headers are unchanged. Generated programs and
native clients are instrumented in the modes stated above.

The combined focused native invocation passes **13 top-level groups in
519.744 seconds**: six new string-argument groups, six existing string-value
regression groups and the whole-frontend checker summary. No group fails.
The invocation includes the fresh frontend gate and one ordinary frontend
build. The older string-value byte comparison still matches all **10,752
values per mode**; this is not credited as additional new input coverage.

## Go checks and progress

KIR native/foreign/reference-copy regression passes **74 top-level groups in
20.309 seconds**. Full native import/discovery tests pass in **89.746 seconds**.
Source compiler, source CLI, binding CLI and public CLI checks pass. Capability
report tests pass in **20.576 seconds** after both reports are regenerated.
These are focused regressions, not a full repository test run.

Full Go vet retains three pre-existing warnings: two oversized-shift reference
expressions and one parallel-loop self-assignment. Remaining analyzers pass
with only `shift` and `assign` disabled. This is not an unqualified full-vet pass;
all mandatory Kenbi axes stay enabled.

Correspondence catalog **4** retains its row IDs, goals and fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`.
Low-level correspondence remains **6 supported / 24 partial / 7 pending**,
**30/37 usable (81.1%)**. High-level correspondence remains **0 supported /
18 partial**. The original source plan remains **2 supported / 46 partial /
0 pending**, **48/48 usable**. These are selected inventories, not whole-C++
or whole-language completion. New argument categories extend partial native
string scopes without promoting general source reference variables.

Mutable string references, mutable/rvalue view references, view-reference
results, wide/custom strings, native exception translation and allocator
budgets remain separate work. Existing string reference results still force
copies even from mutable rvalues; this change does not silently move out of
borrowed native owners.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeStringArguments.*|NativeStringValue.*|Kenbi)$' -count=1 -v -timeout=30m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|ForeignCPP.*|ForeignReferenceResult.*)$' -count=1 -v
go test -buildvcs=false -count=1 ./internal/cppbindings ./tools/coverage-report
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Frontend, KIR, bindings and checker paths are relative to their source directories;
test/example paths are project-relative. These are scoped inventories, not a
whole-repository attestation.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 308 | `1027177a214dacd522632a0997e9aca43a53349a8052659e34c4351618bd76d8` |
| Native import/discovery Go implementation | 24 | `8c44d05fc4affab26cbf7938b70fa5755447a52c4fb5868cbe84e0dc640ac4b0` |
| New/updated argument tests and public example | 13 | `fb5f99f02b9464697c453f3b4b5d8bb5132c4c55e345b5fb09c84a364b2f3927` |
| Committed checker implementation | 22 | `1ea802d564504dfb2c34672c5c77e71fdc2ef3e6fa6f2490daa0ce6dcc3d495f` |
| Ordinary frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `e45b973e3a526db1d07c678dd341e8f9bfaf1a7b6fc989d89eacbb1d0cbe6029` |

All 397 frontend source/header hashes match the ordinary frontend snapshot.
All 22 checker implementation files match the recorded committed source
byte-for-byte. No sibling working-tree implementation is used for the build.
The frontend implementation and KIR wire schema are unchanged.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including committed checker/dependency copies, build caches, the
frontend snapshot, generated catalogs/C++, binaries and raw logs. It contained
**3,665 files / 270 directories**, occupying **336,719,872 allocated bytes
(321.12 MiB)** across unique filesystem inodes, including directories.
Logical non-directory size was **322,576,045 bytes**. Unrelated temporary files
were retained. Public examples, tests and this verification record remain.
