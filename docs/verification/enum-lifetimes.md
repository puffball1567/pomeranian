# Shared, weak and bounded native enum storage

Run date: 2026-11-15. [API contracts](../cpp-native-enums.md#shared-and-bounded-enum-storage).

Concrete scoped native enums now compose with `SharedBox<E>`, `WeakBox<E>` and
`BoundedBox<E>`. The frontend and KIR classifiers admit complete enum payloads
without widening the primitive-payload predicate used by unrelated APIs. Existing
generic shared-pointer and fixed-slot runtimes supply allocation, copying,
observation, moves and automatic destruction; there is no enum-specific runtime.

Source-module publication now accepts standalone aliases for all validated
shared, weak and bounded payloads. Aliases create neither allocations nor slots;
ordinary storage/lifetime checks still apply at use sites. The module graph
exercises all three enum handle aliases and exported helper signatures.

All eight fixed-width signed/unsigned representations preserve native
header/symbol/underlying-type identity and exact payload bits. Different enums
cannot be substituted merely because their representation matches. Checked
absence and expiration produce a typed zero snapshot; zero need not be a named
enumerator. Native header and representation guards remain active even when
only a wrapped function signature mentions the enum.

## Permanent workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendEnumLifetimes` | 768 input pairs × eight enum representations × four pool capacities = 24,576 cases, 46 observations each |
| `TestCPPFrontendEnumLifetimeShapes` | Eight executable graphs: seven compositions and one two-file module graph |
| `TestCPPFrontendEnumLifetimeRejections` | Twelve invalid programs with stage-specific checks, missing-capacity rejection and three explicit C ABI handle rejections |
| `TestCPPFrontendEnumLifetimeCompilerMemory` | 23 compiler graphs: eleven valid, three downstream ownership-invalid and nine frontend-invalid |
| `TestCPPFrontendEnumLifetimeAllocations` | 128 iterations × eight enum representations = 1,024 combined shared/bounded lifecycles |
| `TestNativeEnumLifetimeProfiles` | Canonical KIR transport, ownership modes, nominal payload validation, hosted/capacity requirements and closed container/generic/ABI boundaries |

The differential matrix checks **1,130,496 observed values per working native
configuration**, plus zero occupied pool slots after each of 3,072 evaluator
calls. Shared scenarios are deliberately repeated under the four bounded
configurations. These counts describe executed cases, not unique inputs or
exhaustive enumeration. The 768 pairs comprise 512 deterministic seed pairs
and a 16 × 16 matrix of zero, boundary, sign/high-bit and alternating patterns.

The handwritten Go oracles independently model typed integer values, logical
strong counts/control-block identity and a bounded slot table. They do not
depend on GC scheduling, generated C++ helper code or C++ ABI layouts. Their
observations cover retained aliases, weak copies/identity after expiration,
independent scalar snapshots, null handles, returned/rebound parameters, pool
capacities **0, 1, 2 and 4**, exhaustion, checked write failure, moves, consuming
calls, slot reuse and replacement. Assignment evaluates its new allocation
before releasing its previous owner, including a failed replacement at capacity.

Executable compositions include shared handles in loop/switch scopes, expired
returned observers, retained strong returns, bounded loop/jump cleanup,
conditional factories, unique/shared/bounded value exchange, a uint64 slot
reused for uint8, automatic cleanup during handled exceptions and source-module
aliases/functions. Invalid ownership programs are rejected rather than executed.

## Executed functional results

The final frontend passed the **24,576-case differential matrix** under Clang
O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (**72.95s**).
Canonical KIR transport is checked on each capacity path. All **eight executable
graphs** passed Clang O0/O2 UBSan, ASan/UBSan and full Valgrind (**31.68s**).
The twelve staged rejections, missing-capacity rejection and three public C ABI
rejections passed (**0.06s**).

All **23 compiler-memory graphs** passed ASan/UBSan (**224.83s**, including the
independent instrumented compiler build) and full Valgrind (**32.65s**), with
identical KIR/diagnostics and expected normal rejection statuses. The complete
compiler-memory group passed in **257.71s**. The final nine-group source batch
passed in **671.354s**, including the complete frontend gate and ordinary build.
The preceding interrupted or failed probe-development batches are not counted
as passing runs.

Existing unique-owner enum storage also passed its **6,144-case × 29-observation**
Go comparison in all five working configurations (**36.64s**), with all fourteen
owner rejection cases still rejected. The existing shared and bounded rejection
groups passed with their updated concrete-payload diagnostic expectations.

The **1,024-lifecycle counter test** passed all four strict-counter native modes
and its independent full-Valgrind variant (**12.49s**). All **24 selected KIR
groups** passed (**1.731s**), including nominal payload rejection, shared/bounded
validation, shared controls and native enum storage/flag/container regressions.
An old control-closure rejection fixture now uses an unsupported complex payload
instead of the already-supported floating weak payload; production float
admission remains unchanged.

Existing native type-module regression also passed: the **64 × 86 observation**
Go comparison ran in all five working configurations; type-only enum/callback/
record/native-owner imports ran under O2 UBSan, ASan/UBSan and full Valgrind.
Its eighteen invalid module graphs and four native ABI boundary cases remained
rejected. All four selected module groups passed in **134.733s**, including a
fresh complete frontend gate.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed, with
production `go vet` passing for these packages and KIR. All three generated
progress reports were refreshed. These are targeted checks, not a claim that
every repository test ran. Durations include compilation where applicable and
are not target runtime benchmarks.

The CLI example prints `42` and exits zero under Clang O2 ASan/UBSan, UBSan
alone and plain non-PIE compilation. Its separate three-axis Kenbi gate covers
**39 function-name entries**, with zero findings/vouches and an empty trusted
frontier in the flow summary. Full Valgrind reports **zero errors, 3 allocations /
3 frees, zero bytes / blocks at exit**. Regeneration through the final frontend
produces byte-identical C++ to the checked and executed artifact.

## Allocation contracts exercised

The native probe requires one combined allocation for shared creation on the
tested libraries, no new allocation for strong/weak copies or weak reads, no
control-block release while a weak alias remains, and release after the final
weak alias ends. A controlled allocator rejection is caught by the existing
factory and produces an empty shared handle. It does not exhaust process memory
or deliberately terminate a program.

Bounded creation, capacity exhaustion, checked reads/writes, moves, consuming
calls, reuse and final destruction require **zero heap allocations/releases**.
Live-slot counters check full capacity, one slot freed by consumption, immediate
reuse and zero occupied slots at scope exit. Shared allocations do not consume
bounded slots; `boxSlots` does not constrain the shared heap.

Volatile factory pointers fix materialization before allocation snapshots.
Ordinary production optimizations remain enabled. A separate Valgrind variant
keeps values, weak lifetimes and slot counts while omitting custom allocator
count assertions and injected allocator rejection, because Valgrind interposes
new/delete. Full leak/error checks remain enabled in that variant.

Probe development exposed an incorrectly named release helper whose body only
read its parameter: inference correctly borrowed it, so its caller retained the
slot. The fixture now performs an actual local ownership transfer. Large matrix
results use ordinary fixed-array spreads within the existing expression budget.
Pre-fix runs are not counted as passing; production borrow rules, expression
limits and allocation runtimes were not changed to satisfy those probes.

## Static and runtime checking policy

Kenbi runs before C++ compilation. The complete frontend gate covers **196
translation units / 621 reported function-name entries**, with ownership,
bounds and initialization explicitly file-wide, zero findings and zero unsafe
vouches. Static controls detect double-free, unvalidated indexing and
uninitialized reads without executing those invalid programs. Generated probes
have separate gates with all three mandatory axes. No suppression or reduced
mandatory analysis axis is used. Legacy frontend `memoryFunctions` / `verified`
counts are zero; affirmative scope metadata and controls establish active checks.

Sanitizer builds use the permanent harness's non-PIE configuration, ASan/UBSan
and `ASAN_OPTIONS=detect_leaks=0`. LSan controls identify the unsupported ptrace
environment: those skips provide **no leak-free evidence**. Full Valgrind supplies
the working leak checks. Compiler-memory tests compare each accepted graph's
KIR or each rejected graph's diagnostic byte for byte against the ordinary
frontend, with normal error exit statuses for rejected input.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendEnumLifetime' -count=1 -timeout=40m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^Test(NativeEnum|SharedBoxes|SharedControl|BoundedBox)' -count=1
```

The [CLI example](../../examples/enum-lifetimes.kirsrc) requires `-box-slots 1`
and its adjacent native enum header on the C++ include path. It combines an
expired weak observation's preserved value snapshot with a checked bounded
write, returning `42` while a second bounded allocation is absent.

Sharing remains explicit and immutable; ordinary values/unique owners acquire
no reference-count overhead. Native enum headers retain their hosted-profile
requirement even with bounded storage. Source enum declarations, nested or
aggregate shared/bounded payloads, shared mutable graphs/cycles, raw references
into these handles, public native handle ABI, shared generic/capture profiles
and a freestanding native-header profile remain outside this slice. A fixed
slot count does not establish a whole-program allocation or WCET bound.

The unchanged original 48-goal source plan remains **2 complete / 46 partial /
0 pending** (**4.2% complete**, **100% first-use reach**). The selected native C++
inventory remains **6 complete / 22 partial / 9 pending** of 37; all eighteen
managed API goals remain partial. Three additional enum storage profiles now
have usable source paths, extending existing partial goals rather than closing
their full acceptance scope. These are not whole-language completion rates.

## Source provenance

Kenbi was freshly rebuilt from the captured source, based on checkout HEAD
`f3ef337918f8761d57ed504365e18d8fe113a0d3`. Its 22-file canonical manifest
SHA-256 is `038c3d0b79ac8812a6afe08b63af538d51a4d1f008ea6dce16e132159bcdbe29`.
The eight-file checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifests map relative filenames to file SHA-256 values in UTF-8 JSON
with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Frontend `.cpp` / `.hpp` | 355 | `7d68c5de5088941041e6a1cef703fdceac3a784298cdaeb683841eb7fa811933` |
| Flat production KIR `.go`, excluding tests | 276 | `7284ba96028611437ccefba7838ef096bf7f63684d7c80de5943a4b01184e216` |

The ordinary frontend snapshot binary SHA-256 is
`59ad8ed75269de293af026e46beb75820e90bd36eed408850449ef626a56ef8c`.
Snapshot reuse verifies complete source, compiler/flags and binary fingerprints.
The instrumented compiler is built independently. Toolchain: Clang 14.0.0,
GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1, Linux amd64.

## Temporary-file cleanup

After all checker, compiler and test sessions completed, the exact task-owned
temporary root was removed, including captured checker/dependency source, Nim
and Go caches, both frontend snapshots, test executables, generated native
programs, intermediate objects, manual module sources and raw logs. Removed
allocated storage: **764.3 MiB** (unique inodes). Permanent tests, source
examples and verification reports remain in the project. Unrelated temporary
files were left untouched.
