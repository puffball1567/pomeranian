# Value snapshots before owning receiver borrows

Run date: 2026-11-16. [Language contract](../cpp-owner-call-snapshots.md).

Direct non-generic ordinary methods with a stable named owning receiver can
finish concrete copy-value arguments before their final inferred receiver
borrow. The frontend records `snapshotArguments`; KIR validates its shape,
checks arguments in order, and rechecks receiver liveness before the call.
The dedicated C++ emitter materializes complete values in order and moves them
into the callee. No caller-supplied manual lifetime annotation or unsafe vouch
is introduced.

## Permanent observations

The handwritten Go comparison covers **1,550 input observations × 12 payload
types × 8 returned values = 148,800 values per execution mode**. Payloads are
bool, eight fixed-width integers, float32, float64 and owning strings. The
inputs comprise thirteen boundary seeds, 1,025 consecutive seeds and 512
deterministic random seeds; repetitions are observations, not distinct inputs
or exhaustive coverage.

The source performs same-receiver read/put calls, lazy conditional argument
evaluation, nested mutating `Flip` calls and a two-argument `Pair` that must
preserve the first read before the second mutation. The independent Go oracle
uses ordinary pointer receivers and explicit temporary observations, rather
than relying on Go's different ordering between plain loads and nested calls.
Floating outputs compare complete bits, including NaNs and signed zeros;
strings compare all bytes. No floating arithmetic is used for these copies.

The source matrix carries **84 checked snapshot-call expressions**. Their
metadata and the inferred ownership modes survive encode/decode with stable
canonical transport.

A scalar probe runs **1,024 evaluations × 193 state updates = 197,632 updates**
with receiver-derived arithmetic arguments. Its 4,096 values match handwritten
Go checksum **7771643922100790147**. The allocation counter allows at most the
initial Box allocation per evaluation and requires balanced releases; compiler
allocation elision is allowed. Both throwing and nothrow allocation families
have corresponding deallocators. The Valgrind variant keeps the workload and
checksum but omits allocation-count assertions because of allocator
interposition. This is a heap-allocation check, not a runtime speed benchmark.

Fifteen executable compositions require result `42`. They cover plain metadata
and Box reads before later mutations, successive mutating value arguments,
fixed-array/record/string/callable snapshots, helper observations, consumption
of a different owner during argument evaluation, recursive updates, lazy boolean
arguments, nested snapshot calls, const-root read-only calls and a copied
observation through a Ref into a different owner.

Eight negative sources reject const-root mutation, receiver consumption during
argument evaluation, reuse of a different consumed owner, a live Ref into the
receiver, conflicts within an argument or an unstaged enclosing expression,
simultaneous conflicting owner parameters and getter-to-mutator calls. The
invalid programs are analyzed and never executed.

KIR-specific tests check shape admission, unchanged unmarked-call restrictions,
stable transport, receiver rechecking after argument consumption, const and
explicit readonly capabilities, owner-valued argument rejection, and strongest
use propagation to enclosing expressions.

## Compiler and runtime memory checks

The instrumented frontend workload contains **23 core source-module graphs**:
the typed matrix, scalar workload, fourteen core compositions, the published
example and six core ownership negatives. Their normal KIR/diagnostics must
match independently built ASan/UBSan and full-Valgrind compiler results byte
for byte. Copied-reference interoperability and the two additional liveness
rejections are checked through the ordinary frontend/KIR and their applicable
native execution tests; they are not counted in the recorded 23-graph probe.

Generated matrices use Clang O0/O2, GCC, ASan+UBSan and Valgrind. Composition
probes use Clang O0/O2, ASan+UBSan and Valgrind. The independent compiler build
uses ASan+UBSan, non-PIE and DWARF4. No runtime crash, allocation exhaustion or
loop-budget failure is used as a positive control.

LSan runtime positive controls report ptrace incompatibility in this environment.
Those skips supply **no leak-free evidence**. ASan uses `detect_leaks=0`;
full Valgrind uses `--leak-check=full --show-leak-kinds=all
--errors-for-leak-kinds=all --error-exitcode=99` as the working independent
leak check. The runtime findings apply to exercised paths, not all possible
programs.

Kenbi runs before any compiler/generated C++ compilation. Static-only controls
must detect double free, unchecked indexing and uninitialized reads. The
frontend gate covers **200 translation units / 633 reported function-name
entries** with file scope on ownership, bounds and initialization, no unchecked
function names and no unsafe vouches. The aggregate `memoryFunctions` and
`verified` counters are zero; the scope entries are not described as 633 memory
proofs. Checker sources were freshly captured and successfully release-built
for this run.

## Executed results

The **20-group core/source regression selection** passed in **601.632s**.
It includes the 23-graph instrumented compiler workload: ASan+UBSan passed in
**257.76s**, including its independent compiler build; full Valgrind passed in
**41.59s**. The compiler-memory group took **299.59s**.

The **six-group final call selection** passed in **199.122s** with a fresh
whole-frontend Kenbi gate and verified ordinary snapshot reuse. It includes
all eighteen positive preflight graphs, 84 transported call contracts, the
148,800-value Go matrix, allocation probe, all fifteen executable compositions
and eight downstream ownership rejections. The C++ frontend and snapshot
emitter are identical across these selections. The final admission/liveness
checks additionally cover copied-reference observations.

The final Go matrix passed Clang O0/O2, GCC, ASan+UBSan and full Valgrind. LSan
positive controls skipped with their ptrace diagnostic, contributing no
leak-free evidence. The scalar probe matched its Go checksum and allocation
bounds in every working configuration. The compositions passed Clang O0/O2,
ASan+UBSan and Valgrind.

The core selection also covers existing owning methods/setters, their earlier
typed matrices, allocation profiles, receiver contracts and rejection groups,
class nominal behavior and ordinary Box borrowing. A separate **27-group KIR
selection** passed in **7.506s**, including snapshot shape/flow tests, NoConsume,
recursive ownership inference, temporary/stable owner arguments and sequencing.
The four coverage/source-driver/CLI packages and vet for KIR, sourcecompiler,
sourcecli, coverage-report and the Hakuryu command passed. These are selected
regressions, not a complete repository run. Durations include compilation,
checker work and instrumentation; they are not runtime speed measurements.

## CLI example

The published example was generated by the `hakuryu` command with `-executable`.
Before compilation its C++ passed a separate three-axis Kenbi gate with
33 reported function-name entries, zero findings and no unsafe vouches.
Clang O2 ASan+UBSan and the ordinary O2 executable under full Valgrind both
printed `42` and exited zero. Valgrind reported zero errors, 2 total allocations /
2 frees and zero bytes / blocks at exit. The allocation total includes process
I/O runtime activity; it is not a count of Box allocations.

## Reproduction

From the project root, select a working Kenbi release executable and run:

```sh
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnerCall' -timeout=30m -count=1 -v
```

The current compiler-memory fixture inventory additionally includes the three
reference/liveness interoperability cases described above. The recorded
instrumented-core measurement remains 23 graphs. Running the complete current
selection executes the expanded 26-graph inventory.

## Source provenance

The checker capture is based on HEAD
`348886e40bad226bf2546c652a4afe562056473c`, with package version 0.1.2 and
working-tree sources. Canonical manifests map relative filenames to SHA-256
values in sorted-key, two-space-indented UTF-8 JSON without a trailing newline.

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend C++ source/headers | 363 | `e26ece032bbf6d0eee5579b5db229c3a5a62692f75892d439ee78e7c444655be` |
| Flat production KIR Go, excluding tests | 279 | `f9cb76d76b0f5c8437ceb102a377432160d5b588479641009b2033127b85d518` |
| Kenbi Nim source/package metadata | 22 | `ab0a890154999410557b5329f2c75c676bc9fcc37c60fecb8f8fd8b21d295eb7` |
| Checksums dependency | 8 | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |

The ordinary compiler snapshot binary SHA-256 is
`edd466beb03dd16cc19e51ca368faf48ab1f322966b0cfc5589ae8703fdb3737`.
Snapshot reuse checks source/compiler/flags/binary consistency, not artifact
authenticity. The instrumented compiler is built independently. The CMake
inventory check also requires every frontend translation unit exactly once;
`owned_method_calls.cpp` is included in the distributed target.

## Progress accounting

The original 48 source goals remain **2 complete / 46 partial / 0 pending**
(4.2% complete, 100% first-use reach). The separate native correspondence
inventory remains **6 complete / 22 partial / 9 pending out of 37**; all 18
high-level entries remain partial. This extends existing usable class and
ownership goals. It is not a percentage of all C++ syntax or total remaining
effort.

See [source progress](../cpp-source-progress.md),
[correspondence inventory](../cpp-hakuryu-correspondence.md), and permanent tests
in `internal/cppfrontendtest/owner_call_*_test.go` and
`kir/snapshot_owner_calls_test.go`.

## Temporary-file cleanup

Task-owned checker copies, Nim/Go caches, compiler/program artifacts and
temporary logs were removed after results were recorded. Unique-inode
allocated blocks measured **522.1 MiB** (547,414,016 bytes)
immediately before deletion. No unrelated temporary directory was removed.

## Subsequent default-argument support

[Owning default adapters](owner-defaults.md) extend the checked receiver profile
to omitted trailing arguments. The fully supplied restriction recorded above
is superseded for those direct non-generic instance calls. Generic, rest and
indirect profiles retain their separate restrictions.

## Subsequent fresh-owner arguments

[Fresh owner arguments](fresh-arguments.md) extend complete argument
materialization to independent owning results. Bare named owners and partial
field moves retain their existing restrictions. The copy-value measurements
above remain their recorded workload rather than coverage of all owner families.
