# Cross-array Box ownership transfer verification

Run date: 2026-11-12. [API reference](../cpp-owned-arrays.md).

The workload covers `arrayBoxTransfer`, `arrayBoxTransferAll`,
`arrayBoxExchange`, `arrayBoxReserve` and `arrayBoxCapacity` from TS-like source
through the C++ frontend, KIR ownership and native C++. Both array bindings stay
owned by their caller; element owners move or swap without cloning payloads.

## Workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayTransfer` | 512 input rows × 11 payload types = 5,632 cases; 146,432 payload observations plus two lengths and fifteen-bit flags per native configuration |
| `TestCPPFrontendOwnedArrayTransferShapes` | Eight source graphs: direct same-vector contracts, two fields of one record, temporary source fields, forwarded mutable calls, draining loops, const capacity reads, unsigned extremes/receiver-dependent indices and module re-export |
| `TestCPPFrontendOwnedArrayTransferRejections` | Thirteen source programs: const receivers, moved source, ordinary exclusive-call aliasing, conflicting index effects, mismatched owner types and malformed arity/index/type arguments |
| `TestCPPFrontendOwnedArrayTransferAllocations` | 128 × three complete lifecycles with per-operation allocation/release counters, both preallocated and unreserved destinations |
| `TestCPPFrontendOwnedArrayTransferCompilerMemory` | 23 compiler graphs: 10 valid programs, 6 downstream ownership rejections that emit frontend IR and 7 frontend type/syntax rejections |

The independent handwritten Go oracle stores pointers in two slices, swaps them
and removes/appends pointers using ordinary slice operations. It does not model
C++ vector growth, erasure or unique-owner assignment. The scalar families are
signed/unsigned 8-, 16-, 32- and 64-bit integers, boolean, binary32 and binary64.
Floating observations retain all bits, including NaNs and signed zero.

Each row observes both arrays after exchange, after a single transfer and after
a bulk transfer, followed by a same-array exchange. Inputs cover every valid
pair for a two-element destination and three-element source, negative/minimum/
maximum signed positions, and checked unsigned maximum/narrow capacities in
composition cases. Capacity comparisons use portable minimum/stability
properties, not an assumed vector growth policy or exact capacity value.

The native matrix uses Clang O0/O2, GCC, ASan/UBSan and full Valgrind. Source
compositions use Clang O0/O2, ASan/UBSan and Valgrind. Instrumented frontend runs
compare all 23 graphs' IR or error diagnostics and exit status with the ordinary
compiler. The previous sixteen owning-array groups also run in the full batch,
including another 68 compiler graphs and three separate 5,632-case matrices.

## Ownership and allocation evidence

Receiver mutation inference checks **both** arrays. The dedicated intrinsic
alias rule permits stable overlapping receivers only for these guarded
operations: identical-vector transfer returns false before mutation, while
exchange remains defined. Generic user/foreign calls do not inherit that rule.
Read-only, moved and observed roots retain their checks. Index observations end
before mutation; conflicting index effects and receiver-construction transfers
retain the ordinary exclusive-use checks. No escaping element view is added.

The counted allocator workload is separate from sanitizer/Valgrind interposition
and runs with Clang O0/O2 and GCC. It checks:

- Two initial vectors contain five Boxes: seven initial allocations.
- Reserving each vector adds one buffer allocation and frees one previous
  buffer without destroying a payload. Smaller valid requests and invalid
  signed-minimum/unsigned-maximum requests change neither count.
- Prepared single/bulk transfers and exchanges, including direct same-vector
  cases and empty-source operations, add **zero allocations and releases**.
- Clearing the final destination releases exactly five Boxes. Retained source
  and destination capacities remain stable through the operations.
- With an initially unreserved empty destination, single transfer adds one
  vector allocation and releases no Box; bulk transfer likewise adds one
  vector allocation without Box allocation/release.
- All three complete lifecycles balance allocations and releases.

`TestOwnedArrayTransferNativeSafety` additionally exercises KIR→C++ independently
of source parsing across 128 sequences, including distinct empty vectors,
identical vectors, both storage bounds and owner ordering. It uses GCC O0/O2,
Clang O2, ASan, UBSan and full Valgrind. Pure KIR contracts check serialization,
both mutable modes, read-only rejection, observation protection, malformed
metadata and the restricted local alias admission.

## Results

The 21-group owning-array frontend batch completed in 889.349 seconds:
20 groups passed and the new differential group failed because its observer
assumed positional record fields. KIR canonicalizes named record layouts. The
corrected observer derives positions by **name from the validated KIR result
descriptor**, retaining the unchanged handwritten Go expectations. Production
operations were not changed for that observer fix. The focused differential
rerun then passed every supported native configuration (134.665 seconds,
including its fresh full frontend Kenbi gate). Thus all 21 distinct groups have
passing results; this is not a claim that the original batch passed unchanged.

All four compiler-memory groups passed, covering **91 source graphs** under
ASan/UBSan and Valgrind. New transfer compositions, thirteen rejection cases
and allocation-count probes also passed. The final KIR regression passed in
41.797 seconds, including the distinct-empty-vector native case, ownership
inference, array layout, owner record and control-condition checks. Coverage
report, source compiler, source CLI and CLI command tests passed, as did
`go vet` for those production packages and KIR. These are targeted regressions,
not a claim that every repository test was run or passed; the separate
[known returning-branch checker report](kenbi-returning-branch.md) remains.

The full frontend Kenbi gate covered **184 translation units and 595 reported
function-name entries**, with ownership, bounds and initialization explicitly
file-wide for every unit. Findings and unsafe vouches were zero; the legacy
`memoryFunctions`/`verified` counters both reported zero and are not used as
scope evidence. Static positive controls required detection of double-free,
unvalidated index and uninitialized use before any C++ build. Each generated
program had its own Kenbi gate.

The runnable [CLI example](../../examples/owned-array-transfer.kirsrc) produced
`42` with the checked frontend and current CLI. Its generated C++ passed Kenbi
on all three axes (33 reported function-name entries, zero findings/vouches),
then ran with non-PIE Clang ASan/UBSan, UBSan alone and ordinary O2. Full
Valgrind reported **zero errors, 8 allocations/8 frees and zero bytes/blocks
remaining at exit**. The non-PIE flags match the established native test matrix.
An initial additional standalone PIE ASan invocation terminated with SIGSEGV;
its diagnostics were not retained by that command, so the cause is unresolved
and that invocation is not counted as a pass. The generated source was
unchanged for the successful non-PIE checks. No deliberate crash test was added.

LSan's runtime positive control reported an unsupported ptrace environment;
LSan cases were skipped and provide **no leak-free evidence**. Leak results here
come from working full Valgrind runs. ASan used `detect_leaks=0`, independently
of its address-error checks.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArray.*$' -count=1 -timeout=45m
```

The full C++ frontend gate and ownership/bounds/initialization positive controls
precede compilation; generated programs have separate Kenbi checks. No safety
vouch, finding suppression, weakened warning flag or intentionally crashing
application test is added. LSan supplies no leak evidence when its runtime
control is unsupported; working ASan/UBSan and Valgrind remain required.

The fixed catalogs retain their goals and totals: source plan 48 (2 complete,
46 partial), selected low-level correspondence 37 (6 complete, 22 partial,
9 pending), managed correspondence 18 (all partial). New transfer/storage
operations expand existing partial goals without changing the denominators.
Test-case counts are workload evidence, not a language-completion percentage.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1.
The fresh release checker was built from Kenbi revision
`67a40d20961b1a4b2765696fffaf928fe6dd72f9`, with `checksums` 0.2.2.
The copied runtime sources and package manifest were compared with the current
checkout after the final checks and were unchanged. No Kenbi source modification,
suppression or safety vouch was needed.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `5ed6ed22e6d90832563309047028086ff7ada95a3074cb5fabe931ac71f29761` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Checker release binary | `74c45d477415c6c7df52730388e841fb1923203d40ee3b4447b8a87b6c682ef9` |
| Frontend source/header inventory (331 files) | `f4b0075ccd52e8052ec40233adaf183e4b9f5066b8899993e444dedd0a3ef560` |
| Ordinary frontend binary | `1c60ec479ba82ead90f1618e9f8379a2b39148e9e0b1ec9e38c471fa941b1ec6` |
| Frontend build manifest | `0547367b8bac0980bd554892db740dfe650f4c40ae78a2ca875463a10082bc27` |
| KIR production Go inventory (242 files, excluding tests) | `881220d0cd2435b7831bff06f8bd26b762c5b6247cdd4529299a6b2f3e9ec677` |
| CLI binary | `e679535c80f2f626abac6b7a4dad21d707594f51580848926eea88aa215d8726` |

Inventory hashes use UTF-8 JSON, sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline. The
frontend manifest's source hashes were compared with all 331 current files.
Fingerprints identify the artifacts tested; they are not proof of checker
soundness or whole-language completeness.

## Temporary artifacts

The task-owned generated programs, binaries, copied checker/dependency sources,
Go/Nim caches and raw working logs were removed after recording the results:
3,310 regular files, 364,481,966 logical bytes (0.34 GiB).
Reproduction uses the repository tests and example rather than retained temporary
binaries. The cleanup was limited to the task-owned build tree.
