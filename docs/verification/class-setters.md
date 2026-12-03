# Value-class setter verification

A later [static setter increment](class-static-setters.md) adds class-qualified
writes; static-setter exclusions below describe this report's original scope.

Run date: 2026-11-15. [Language contract](../cpp-class-setters.md).

Compound property updates were subsequently added and verified in the
[2026-11-16 follow-up](setter-updates.md). Restrictions below describe the
initial setter implementation captured by this report's source fingerprints.
Owning class receivers have a later [borrowing setter profile](owned-setters.md).

Instance property assignment now lowers to a private class-value replacement
function. Setter bodies may update writable fields; bare returns and normal
fallthrough return the updated receiver. A caller replaces its mutable binding
with that result. Copied class values and previously saved bound methods retain
their former snapshots. Ordinary methods/getters remain readonly, and the
existing KIR value-copy, ownership and cleanup rules remain authoritative.

The implementation is split between `frontend/cpp/class_setters.cpp` and its
header, with parser/class expansion and assignment-checking connections. KIR's
production Go backend and transport schema are unchanged by this feature.

## Workloads

| Permanent test | Workload |
| --- | --- |
| `TestCPPFrontendClassSetters` | 1,550 input seeds, full owning-state strings and twelve five-value typed getter/setter/snapshot profiles; canonical KIR roundtrip |
| `TestCPPFrontendClassSetterAllocations` | 1,024 scalar evaluations × five observed values; handwritten-Go checksum and zero evaluation allocation/release assertions |
| `TestCPPFrontendClassSetterShapes` | Thirteen executable source graphs: twelve concrete compositions and one entry-class/imported-helper graph |
| `TestCPPFrontendClassSetterRejections` | Twenty-seven invalid programs: twenty-six frontend errors and one downstream use-after-consume rejection |
| `TestCPPFrontendClassSetterCompilerMemory` | Forty-two compiler graphs: fifteen valid, twenty-six frontend-invalid and one downstream-invalid |

The matrix inputs are thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds. The typed profiles cover eight fixed-width integer
types, boolean, float32, float64 and owning string. Five observations per
profile produce **93,000 typed values per working configuration**. Floating
values use exact raw-bit comparison, including NaNs and signed zeros. These
are executed observations, not an exhaustive enumeration or a unique-input
claim.

Each seed also compares one complete owning-state string containing twenty-one
integer observations and six complete string segments. Fields include an owning
array, a record and a nullable callback. Tests cover early returns, literal
string property selectors, mutable parameter replacement, saved callbacks,
bound receiver snapshots and an internal catch that explicitly restores a
numeric field. The handwritten Go oracle uses an independent struct model,
explicit slice copies and ordinary functions. It does not call emitted C++ or
reuse a generated evaluator.

Executable compositions cover setter-before-getter declarations, omitted void
annotations, setter-only properties, switch returns, chained setters, local
arrows with their own value returns, record-destructured parameters, native enum
identity and deferred native cleanup. Boolean `||=` / `&&=` and nullable-function
`??=` exercise the existing conditional-assignment lowering. Borrowed Box
arguments remain usable; consumed Box arguments are cleaned up; a consumed
BoundedBox argument releases a sole pool slot before the next allocation.

Negative programs check const receivers, incorrect argument/property types,
numeric compound updates, increment, nested paths, reading a write-only
property, calling a setter as an ordinary method, invalid arity/defaults/rest,
duplicate/colliding members, static setters, readonly fields, explicit receiver
rebinding/shadowing, owner-bearing receiver storage and escaping source errors.
Invalid programs are analyzed and exit normally; no rejected program is run.

## Checker and memory policy

The complete frontend inventory receives a fresh Kenbi gate before C++
compilation. Ownership, bounds and initialization must each report affirmative
file-wide scope. Static controls must detect double-free, unvalidated indexing
and uninitialized reads; these controls are never executed. No finding
suppression, unsafe vouch or reduced mandatory axis is used. Generated programs
receive separate three-axis gates before compilation.

Runtime comparisons use Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full
Valgrind. Compiler-memory tests independently build an ASan/UBSan frontend and
compare its KIR or diagnostics byte for byte with the ordinary compiler. Full
Valgrind checks the same accepted and rejected inputs. Non-PIE sanitizer
binaries and DWARF4 debug information follow the permanent harness policy.

The scalar allocation probe stages volatile seeds and reduces all 5,120 values
into an independent Go checksum. Custom new/delete counters cover each
evaluation under the ordinary and sanitizer modes. Its separate Valgrind
variant retains the exact workload/checksum and full leak checks while omitting
counter assertions because Valgrind interposes allocation functions. Owning
class copies keep their ordinary costs; the zero-allocation claim applies
only to the measured scalar body.

## Executed results

The **1,550-seed differential matrix** passed all five working native
configurations in **18.34s**. The scalar allocation group passed in **5.91s**,
with Go checksum **10004664351247210371** and no evaluation allocation or
release. All thirteen executable graphs passed Clang O0/O2 UBSan,
ASan/UBSan and full Valgrind (**36.15s**). All twenty-seven stage-specific
invalid programs were rejected (**0.15s**).

All **42 compiler graphs** passed independent ASan/UBSan (**257.96s**, including
the instrumented build) and full Valgrind (**69.27s**), preserving exact ordinary
KIR/error output. The compiler-memory group passed in **327.60s**. Existing
getter and value-class Go comparisons passed at Clang O0/O2 UBSan with 203
inputs each; all 24 existing getter rejection cases remained rejected.
The final eight-group source batch passed in **709.311s**, including its fresh
whole-frontend Kenbi gate and ordinary/instrumented builds.

Kenbi checked **197 frontend translation units / 625 reported function-name
entries** with ownership, bounds and initialization file-wide, zero findings
and zero unsafe vouches. Legacy `memoryFunctions` / `verified` counts are zero;
the affirmative scope metadata and static controls establish active checking.
The checker was rebuilt from its current working-tree source, and all captured
source hashes still match the live source.

The CLI example prints `42` and exits zero under Clang O2 ASan/UBSan,
UBSan alone and ordinary non-PIE compilation. Its separate three-axis Kenbi
gate covers **24 function-name entries** with zero findings or unsafe vouches.
Full Valgrind reports **zero errors, 2 allocations / 2 frees and zero bytes /
blocks remaining at exit**.

LSan positive controls report the environment's ptrace incompatibility. These
skips provide **no leak-free evidence**. ASan uses `detect_leaks=0`; full
Valgrind supplies the working independent leak checks.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed.
The three generated progress documents were refreshed, and the complete
coverage-report package passed again after its final catalog changes
(**17.172s**). Production `go vet` passed for these packages and KIR. These
are targeted results, not a claim that every repository test ran. Durations
include compilation where applicable and are not runtime benchmarks.

## Reproduction and scope

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ClassSetter|ClassGetters(Differential|Rejections)$|ClassesDifferential$)' \
  -count=1 -timeout=40m
```

The [CLI example](../../examples/class-setters.kirsrc) returns `42`.
This profile does not add reference-identity classes, inheritance, static or
generic setters, arbitrary nested setter targets, move-only receiver storage,
source-class declarations in dependency modules or an external native-class
ABI. Handled errors do not imply automatic rollback: the test setter restores
its own field explicitly. Escaping setter errors remain rejected.

The original 48-goal source plan remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The selected native C++ inventory
remains **6 complete / 22 partial / 9 pending** of 37, and all eighteen managed
API goals remain partial. Setter support expands existing partial goals; these
figures are not whole-language completion or exhaustive C++ syntax coverage.

## Source provenance

Kenbi was rebuilt from a captured working tree based on HEAD
`f3ef337918f8761d57ed504365e18d8fe113a0d3`, including its 0.1.2 package metadata.
Its 22-file canonical manifest SHA-256 is
`da54fcfc707bcd6865cba5db07bd9dd1fe4273c88b59d9fce0ee758607ad14c4`.
The eight-file checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifests map relative filenames to file SHA-256 values in UTF-8
JSON with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend `.cpp` / `.hpp` | 357 | `9b4490b37d97490d1993e8b772bf040e80a1e86379b5694d92fbfe7fe1511668` |
| Flat production KIR `.go`, excluding tests | 277 | `44ab4a78031f6c4e02fc94f062ba42d81edc6e9948f55abd8cfe2ed0f8cd6573` |

The ordinary frontend snapshot's source inventory equals the current source
inventory. Its binary SHA-256 is
`cb0d5f2b35cf7e34c91f7398d78f06ea0409778e86e0dc6a1f6a50c265495769`.
Snapshot checks establish source/compiler/flags/binary integrity, not artifact
authenticity. The instrumented compiler is independently built. Toolchain:
Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Temporary-file cleanup

After the checker, compiler and test sessions finished, the exact task-owned
temporary root was removed. This included checker/dependency copies, Nim/Go
caches, ordinary and instrumented frontend binaries, snapshots, generated
programs and raw logs. Removed allocated storage: **426.3 MiB** (unique
inodes). Permanent implementation, tests, example and reports remain in the
project. Unrelated temporary files were left untouched.
