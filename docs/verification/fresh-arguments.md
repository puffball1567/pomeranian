# Materialized owners in instance call arguments

Run date: 2026-11-17 (JST). [Language contract](../cpp-fresh-arguments.md).

Owning instance calls now materialize complete fresh owning arguments before
the final receiver borrow. A mutable local supports read or exclusive borrowing;
only a consuming parameter moves that local. Returned ownership stays live.
The existing snapshot flag, NoConsume contract, ordinary expression validation
and ownership-flow checks remain active. Bare named owners are not silently
materialized, and named-record partial owner moves remain rejected.

Direct whole owning-array field replacement also uses the existing prepared
move-assignment path. The incoming owner is complete before the previous array
and element owners are released. Readonly/borrowed inputs, partial moves and
compound owner updates retain their rejection rules.

## Permanent workloads

The handwritten Go matrix checks **1,550 input observations × 12 payload types ×
12 complete values = 223,200 values per execution mode**. Payloads are bool,
eight fixed-width integers, float32, float64 and owning strings. Inputs comprise
thirteen boundary seeds, 1,025 consecutive seeds and 512 deterministic random
seeds; repetitions are observations rather than distinct inputs or exhaustive
coverage.

The source constructs owners from receiver observations and factories, borrows
or mutates temporary Boxes, transfers replacement ownership, returns a Box to
the caller, selects owning values lazily, forwards a fresh owner through a
default adapter, and holds two fresh operands through one call. The independent
Go oracle uses uniquely held payload pointers, explicit argument observations
and ordinary pointer receiver methods. Floating values compare complete bits,
including NaNs and signed zeros; strings compare complete byte sequences.
There is no floating arithmetic in these value-copy observations.

Transport checks **72 argument contracts**: twelve readonly borrows, twenty-four
mutable borrows and thirty-six consuming parameters. Every associated receiver
retains NoConsume. Encode/decode preserves these modes and stable transport.

Eighteen executable compositions require `42`: scalar Box construction,
receiver/free factories, fresh-before-value ordering, nested receiver mutation,
mutable fresh borrows on const roots, returned owners, default forwarding,
owned class/record arguments, cloned-array field replacement, whole array
construction, copied Ref observations, selected existing owners, independent
factory consumption, unchanged named-owner calls and readonly getter use.

Two additional resource compositions cover bounded and native owners in all
three passing modes. A one-slot bounded pool must be reusable after each call;
no capacity failure is requested. The C++ move-only counter fixture must release
exactly three created temporary owners and leave zero live native objects.
Its move/copy restrictions and existing import contracts remain in force.

Eleven negative sources reject const mutation, receiver consumption during
argument construction, live receiver views, conflicting uses inside a value
argument or an unstaged enclosing expression, partial field moves, use after
whole-class moves, reuse of selected/factory-consumed sources and mutation from
getters. Raw frontend transport remains normal, followed by KIR rejection.
Invalid target programs are analyzed and never executed.

The scalar probe runs **1,024 evaluations × 193 replacements = 197,632 owner
replacements**, observes 4,096 values and checks handwritten Go checksum
**7771643922100790147**. Each replacement explicitly requests a fresh Box.
Counters permit at most **194 payload allocations per evaluation** (initial
Box plus 193 replacements), at most **two additional simultaneously live
payloads**, and balanced releases. Compiler allocation elision is allowed.
Both throwing and nothrow allocation families have matching deallocators.
Valgrind retains the workload/checksum while omitting interposed allocator
counter assertions. The limits do not claim allocation-free Box construction
or measure runtime speed.

The compiler memory workload contains **34 source-module graphs**: the typed
matrix, scalar probe, eighteen core compositions, published example, two
resource compositions and eleven invalid programs. Ordinary and instrumented
compiler KIR/diagnostics must match byte for byte.

KIR-specific tests cover all five existing owner families in three modes,
nonconsuming receiver retention, mutable local emission, movement only at a
consuming call, canonical transport, named/partial-owner rejection and receiver
liveness after factory evaluation. Array field tests cover record-set and
single-field value-set, inferred mutable/consume contracts, prepared move
emission, readonly/borrowed rejection, partial moves and consumed-input reuse.

## Verification policy

Kenbi runs before any compiler/generated C++ compilation. Static-only controls
must detect double free, unchecked indexing and uninitialized reads. All
**200 frontend translation units / 635 reported function-name entries** require
file scope for ownership, bounds and initialization, no unchecked names and no
unsafe vouches. The reported `memoryFunctions` and `verified` counters are zero;
these scope entries are not described as 635 memory proofs.

Matrices and resource probes use Clang O0/O2, GCC, ASan+UBSan and full Valgrind.
Core compositions use Clang O0/O2, ASan+UBSan and Valgrind. The frontend is built
independently with ASan+UBSan, non-PIE and DWARF4. LSan runtime controls report
ptrace incompatibility, so their skips provide **no leak-free evidence**.
ASan uses `detect_leaks=0`; full Valgrind uses `--leak-check=full
--show-leak-kinds=all --errors-for-leak-kinds=all --error-exitcode=99` as the
working independent leak check. No runtime crash, allocation exhaustion or
loop-budget failure is used as a positive control. Findings apply to exercised
paths, not every possible source program.

## Executed results

All eight fresh-argument source test groups passed:

| Group | Observed result |
| --- | --- |
| Preflight | 23 positive module graphs accepted |
| Contracts | 72 argument modes and associated NoConsume receivers retained through transport |
| Allocation probe | 197,632 replacements; checksum, allocation ceiling, peak-live ceiling and release balance passed |
| Typed differential matrix | 223,200 complete values matched handwritten Go in each of five working modes |
| Core compositions | 18 programs returned 42 in each of four working modes |
| Ownership rejections | All 11 invalid sources rejected by KIR after normal frontend transport |
| Compiler memory | All 34 graphs passed ASan/UBSan and full Valgrind with byte-identical ordinary/instrumented output |
| Resource compositions | Bounded and native probes passed in each of five working modes |

The broader source selection initially passed 25 of 26 top-level groups. The
remaining group exposed a stale native-call rejection: `Add(Create(1), 2)` had
already been supported by concrete native temporary staging, including an
existing positive loop fixture. Its expectation was replaced with an actual
ownership violation, mutation after `take`. A dedicated executable regression
now checks direct, function-forwarded and loop-local native temporaries, four
releases, zero surviving native resources, and absence of `snapshotArguments`
in its KIR. This keeps the existing native profile distinct from the newly
extended instance-call profile.

The complete `TestCPPFrontendNativeControls` group and the new
`TestCPPFrontendNativeTemporaryMutation` then passed in a follow-up run.
NativeControls included its **16 compiler graphs** under ASan/UBSan and full
Valgrind; no compiler-memory subtest was omitted. The new temporary regression
passed Clang O0/O2, GCC, ASan/UBSan and full Valgrind. Thus the initial failure
is recorded and resolved rather than counted as an initially passing batch.

All **37 selected KIR test groups** passed. Coverage-report, sourcecompiler,
sourcecli and Hakuryu CLI package tests passed, as did `go vet` for those
packages and KIR. These are targeted regressions, not a claim that every
repository test was run.

The published example was compiled through the Hakuryu CLI and returned `42`
with ordinary Clang O2, ASan/UBSan and full Valgrind. Before C++ compilation,
its Kenbi gate reported zero findings or unsafe vouches and file-wide checks
on all **33 reported function-name entries** for the three required axes.
Its separate memory-flow counters were 9 memory functions, 9 adopted and
7 verified, with `operator=` in the trusted frontier; this is not a complete
proof claim. Valgrind reported **0 errors and 0 bytes in 0 blocks at exit**.

LSan was skipped only after its runtime positive control reported ptrace
incompatibility. None of these skips count as passed leak checks.

## Source provenance

Kenbi was freshly release-built from captured working-tree sources based on
HEAD `348886e40bad226bf2546c652a4afe562056473c`, package version 0.1.2.
Canonical manifests map relative filenames to SHA-256 values in sorted-key,
two-space-indented UTF-8 JSON without a trailing newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `e10fcf7c8bbe342ab7d24b831d2db3efc7492774c8fabb1424f52fbd511def2e` |
| Flat production KIR Go, excluding tests | 280 | `9572e0438afdacbf2c1bacdb2891a5e297e72346b1c212b60c37a77c79431805` |
| Kenbi source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency | 8 | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |

The ordinary compiler snapshot binary SHA-256 is
`d9d4ec85942be0abb4a59877b6b9b21bc7a36fbfb637cd828b33bb41032c8665`.
Reuse checks source/compiler/flags/binary consistency, not artifact authenticity.
The instrumented frontend does not reuse the ordinary snapshot. The source
CMake inventory also requires every translation unit exactly once.

## Progress accounting

The original source checklist remains **2 complete / 46 partial / 0 pending
out of 48** (4.2% complete, 100% first-use reach). The separate native
correspondence inventory remains **6 complete / 22 partial / 9 pending out of
37**; all 18 high-level entries remain partial. These changes extend usable
class and ownership goals; they do not establish complete C++ language support.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), and permanent tests
in `internal/cppfrontendtest/fresh_arguments_*_test.go`,
`kir/fresh_snapshot_arguments_test.go` and
`kir/owned_array_field_replacement_test.go`.

## Temporary artifact cleanup

The task-owned temporary compiler binaries, dependency snapshots, logs and
build caches were removed after verification. The deleted tree accounted for
**470,089,728 allocated bytes (448.31 MiB)**, measured as
`st_blocks × 512` over unique device/inode pairs before removal. Removal of
the exact task-owned tree was confirmed; unrelated temporary files were not
removed. Permanent tests, examples and this report remain in the project.
