# Default adapters retain owning receivers

Run dates: 2026-11-16–17 (JST). [Language contract](../cpp-owner-defaults.md).

Owning class instance methods retain their nonconsuming receiver contract
through private default adapters. Explicit concrete values finish before omitted
defaults; omitted values evaluate in declaration order with the receiver and
earlier parameters in scope, followed by the method body. A supplied argument
suppresses its default expression. The existing KIR NoConsume, ownership
inference, alias checks and C++ emitter are reused.

The frontend builds an association from compiler function identities to erased
owning receiver types, seeded only by actual owning instance members. It extends
that association through checked default targets with the same first receiver
type. Free/static functions do not acquire a receiver contract merely because
their first parameter is an owning class. No fixture name, input value, name
prefix or unsafe vouch selects implementation behavior.

## Permanent workloads

The handwritten Go comparison covers **1,550 input observations × 12 payload
types × 12 complete values = 223,200 compared values per execution mode**.
Payloads are bool, eight fixed-width integer types, float32, float64 and owning
strings. Inputs comprise thirteen boundary seeds, 1,025 consecutive seeds and
512 deterministic random seeds; repetitions count as observations, not distinct
inputs or exhaustive coverage.

The source calls methods with all omitted defaults, one/two explicit operands,
receiver-derived reads and nested mutation. A default mutates the receiver
before another default reads an earlier argument snapshot. Fresh Box results
and readonly const-root default calls complete the returned observations.
The independent Go reference uses ordinary pointer receiver methods and explicit
wrapper functions for omitted arguments. Explicit temporary observations precede
default computations. Floating payloads compare complete bits, including NaNs
and signed zeros; strings compare complete byte sequences. No floating
arithmetic is used for these value copies.

Canonical encode/decode preserves **60 default-adapter receiver contracts**:
24 readonly borrows and 36 mutable borrows. Every one retains `noConsume`.

Twenty executable compositions require `42`: receiver-derived partial calls,
zero explicit operands, dependent defaults, defaults that mutate the receiver,
const-root and getter reads, setters calling default methods, borrowed/default
Box creation, consumed Box replacement, independent factory results,
array/string/callable snapshots, skipped explicit defaults, nominal aliases,
helper calculations, free/static consumption, nested default forwarding and
an exact `123` explicit-operand/default/body effect trace.

Nine negative sources reject direct and receiver-derived const mutation,
consuming the receiver in explicit/default evaluation, getter-to-mutator calls,
mutation hidden in a readonly method's default, active reference conflicts,
use after whole-class transfer and reuse after a consuming free default call.
All reject during downstream KIR checks after normal frontend transport;
invalid target programs are never executed.

The scalar probe performs **1,024 evaluations × 193 state updates = 197,632
updates**, observes 4,096 values and matches the handwritten Go checksum
**7771643922100790147**. It allows at most the initial Box allocation per
evaluation and requires balanced releases, allowing compiler allocation elision.
Both throwing and nothrow allocation families have matching deallocators.
Valgrind keeps the workload/checksum but omits allocation-counter assertions
because of allocator interposition. This does not claim general zero-copy
forwarding for owning string/container/callable parameters.

The compiler memory workload has **32 source-module graphs**: the typed matrix,
scalar allocation workload, twenty compositions, the published example and
nine downstream-invalid programs. Ordinary and instrumented compiler output
must match byte for byte, including KIR transport and normal diagnostics.

## Verification modes

Kenbi runs before any compiler/generated C++ compilation. Static-only positive
controls must detect double free, unchecked indexing and uninitialized reads.
All **200 frontend translation units / 634 reported function-name entries**
require file scope on ownership, bounds and initialization, no unchecked names
and no unsafe vouches. Reported `memoryFunctions` / `verified` counters are zero;
the scope entries are not described as 634 memory proofs.

Generated matrices use Clang O0/O2, GCC, ASan+UBSan and full Valgrind.
Compositions use Clang O0/O2, ASan+UBSan and full Valgrind. The compiler is built
independently with ASan+UBSan, non-PIE and DWARF4; the same current-source
instrumented binary may be reused within the selected regression batch.
No runtime crash, allocation exhaustion or loop-budget failure is used as a
positive control.

LSan runtime positive controls report ptrace incompatibility. Those skips
provide **no leak-free evidence**. ASan uses `detect_leaks=0`; full Valgrind
uses `--leak-check=full --show-leak-kinds=all --errors-for-leak-kinds=all` and
`--error-exitcode=99` as the working independent leak check. The observations
apply to exercised programs and paths rather than every possible input.

## Executed results

The final **26-group source/regression selection** passed in **607.477s** on
this source inventory, with a fresh whole-frontend Kenbi gate, verified ordinary
snapshot reuse and an independent ASan+UBSan frontend build. All seven new
owning-default groups passed.

The **223,200-value** typed Go matrix passed Clang O0/O2, GCC, ASan+UBSan and
full Valgrind in **17.04s**. The scalar allocation probe passed all five working
configurations in **6.26s**, preserving its checksum, at-most-one initial
allocation bound and balanced release. All **23 positive preflight graphs**,
**24 readonly / 36 mutable adapter contracts**, **twenty executable
compositions** (77.42s) and **nine downstream rejections** (0.05s) passed.

All **32 compiler graphs** passed ASan+UBSan (**0.70s**, reusing the independently
instrumented compiler built earlier in the same batch) and full Valgrind
(**50.89s**). The new compiler-memory group took **51.86s**. The shared
instrumented compiler build and the earlier default-alias memory cases are
included in the batch duration, not in that 0.70s observation.

Regressions cover captured/default aliases and their effects/modules/library
contracts, constructor defaults and integer widths, ordinary default functions,
class nominal checks, existing owning methods/setters, their typed matrices,
allocation probes, receiver contracts and rejection groups, plus the previous
argument-snapshot matrix and Box borrowing. A separate **27-group KIR selection**
passed in **7.242s**, including NoConsume, snapshot admission/liveness,
recursive inference, stable/temporary owners and sequencing.

The four coverage/source-driver/CLI packages and vet for KIR, sourcecompiler,
sourcecli, coverage-report and the Hakuryu command passed. These are selected
regressions, not a complete repository run. Durations include compilation,
checker work and instrumentation; they are not runtime speed benchmarks.

## CLI example

The published `examples/owner-defaults.kirsrc` was generated through the Hakuryu
command with `-executable`. Before compilation, its C++ passed a separate
three-axis Kenbi gate covering 34 reported function-name entries, with no
findings or unsafe vouches. Clang O2 ASan+UBSan and the ordinary O2 executable
under full Valgrind both printed `42` and exited zero. Valgrind reported zero
errors, 2 total allocations / 2 frees and zero bytes / blocks at exit. The
allocation total includes process I/O runtime activity and is not a Box count.

## Source provenance

Kenbi was freshly release-built from captured working-tree sources based on
HEAD `348886e40bad226bf2546c652a4afe562056473c`, package version 0.1.2.
Canonical manifests map relative filenames to SHA-256 values in sorted-key,
two-space-indented UTF-8 JSON without a trailing newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `60bd11f3b5aa02313a2daf927760999c17552921a295db8ec5d28832de566455` |
| Flat production KIR Go, excluding tests | 279 | `f9cb76d76b0f5c8437ceb102a377432160d5b588479641009b2033127b85d518` |
| Kenbi source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency | 8 | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |

The ordinary compiler snapshot binary SHA-256 is
`da15f72fd5c0796b92e302fcec8de1085afd1cad3bd90f67691480d261605582`.
Snapshot validation checks source/compiler/flags/binary consistency, not
artifact authenticity. The instrumented compiler is built independently and
reused only inside the selected current-source batch. Toolchain: Clang 14.0.0,
GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Reproduction

From the project root, select a working Kenbi release executable and run:

```sh
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnerDefaults' -timeout=30m -count=1 -v
```

## Progress accounting

The original source checklist remains **2 complete / 46 partial / 0 pending out
of 48** (4.2% complete, 100% first-use reach). The separate native correspondence
inventory remains **6 complete / 22 partial / 9 pending out of 37**; all 18
high-level entries remain partial. This extends existing class, call and
automatic-ownership goals rather than claiming complete C++ class support.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), and permanent tests
in `internal/cppfrontendtest/owner_defaults_*_test.go`.

## Temporary-file cleanup

The task-owned checker source copies, Nim/Go caches, compiler snapshots,
instrumented/generated programs and temporary logs were removed after results
were recorded. Unique-inode allocated blocks measured **280.3 MiB**
(293,888,000 bytes) immediately before deletion. No unrelated temporary
directory was removed.
