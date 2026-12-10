# Configured Koichiro safety: adoption boundaries

Reviewed against Koichiro revision `bdbabcc5788b238a9b46aba04f9a69e39223cb0c`
on 2026-09-20. This is an integration assessment, not a claim that the new
configured mode is already connected to the language's generated programs.
Additional uncommitted storage-permissions, access-capacity and access-alignment
implementations were inspected on the same date; they are tracked separately
from the revision above.
An additional uncommitted C pointer-rebinding analysis was reviewed on that
date. It preserves buffer-origin, capacity, alignment and lifetime facts across
supported pointer assignments; changing a pointer does not end an outstanding
borrow of its former buffer. Unknown assignments do not inherit old guarantees.
This is relevant to future low-level C contracts, but does not extend the
current C++ capability boundary or enable source pointer syntax here.
Further uncommitted additions reviewed on the same date include required
direct C access checking via `profile.memoryAccess` and ordered do-while
analysis. The former checks supported known-origin access widths and alignment,
but leaves dynamic-index range proofs and heap/MMIO access unverified. The
latter preserves borrow state across body-first execution and control exits;
it does not prove termination or execution time. Neither removes the current
C++ translation-unit restriction.
The uncommitted ordered C for-loop analysis was also reviewed. It preserves
initialization, condition, body and update ordering, including continue and
scope lifetime effects. Unsupported arithmetic remains unverified; it does
not establish an iteration bound or WCET. See `docs/configured_for_loops.md`
in the Koichiro working tree. This is an adoption assessment, not a claim that
configured C++ analysis is enabled here.
The uncommitted unsigned-update model in `docs/configured_unsigned_updates.md`
was also reviewed: standalone unsigned increments/decrements are checked as
reads and writes, but their old exact-value facts are invalidated. Wrapping
updates are not treated as monotonic counters or as a proof of loop bounds.
This remains a configured C capability, not a new guarantee for generated C++.
On 2026-09-21, the uncommitted integer-parameter storage extension documented
in `docs/configured_integer_parameters.md` was reviewed. It gives supported
by-value C integer parameters callee-local storage origins, sizes, alignment
and permissions, with lifetime termination on return. It does not transfer
caller nonzero facts across narrowing conversions or establish general numeric
range proofs. Configured C++ verification remains subject to the same boundary.

| Capability | Intended use in this project | Current boundary |
| --- | --- | --- |
| Forbidden allocation, blocking, waiting and recursion effects | Low-level entry points with explicit execution requirements | Source call-graph constraints, not WCET, termination or machine-code guarantees |
| Protocol-bound persistent borrowing | Model an external operation retaining a buffer until completion | Requires explicit resource/API contracts; not a general DMA or MMIO proof |
| Borrow minimum capacity and alignment | Check known fixed buffers and supported constant offsets against API requirements | Unknown capacity/alignment stays unverified; requirements do not establish facts by assertion |
| Storage write permissions (uncommitted addition) | Reject write borrows/access contracts against tracked const C storage | Origin-based C type permission, not all accesses, heap, global storage or RAM/MMIO region permissions |
| Read/write access capacity and alignment (uncommitted additions) | Require minimum remaining bytes and known alignment for external C buffer calls, without a protocol state machine | Fixed storage and constant offsets only; unknown origins stay unverified, and capacity/alignment do not prove the external implementation follows its contract |
| Contract artifact fingerprints | Detect stale contracts against parsed headers or external artifacts | Change detection, not authenticity or proof that a library was linked |
| Contract compilation and target requirements | Prevent reuse under incompatible Clang arguments, versions, target triples or pointer widths | Not a complete ABI, object-layout or device-semantics proof |

## Current CLI review (2026-11-03)

Revision `97a291f6f72669b6ae9921a09a721814db23d9c7` and a fresh build of its
updated working sources were checked. This project's verifier integrations do
not depend on `knbp`; checks use the current `koichiro` CLI directly:

```sh
koichiro --format=json --compile-commands=<compile_commands.json> <source.cpp> -- -std=c++20
koichiro --emit-contracts --compile-commands=<compile_commands.json> <source.cpp> -- -std=c++20
```

The compiler gate and native-borrow verifier retain these interfaces. Parsed
check/contract outputs agree between the committed and updated working builds
for the verified-borrow header/signature fixture. The required-verifier native
import path, public CLI and mandatory frontend gate pass. The working package
now requires Nim 2.2 or later; these builds used Nim 2.2.10. See the
[executed report](verification/record-field-references.md) for snapshot hashes,
commands, memory checks and the distinction between frontend and generated-code
checking scopes.

The configured C++ effects restriction below still exists in this revision's
`src/effect_facts.nim`. CLI compatibility does not enable configured low-level
C++ verification or change the manual-block adoption boundary.

## Current ownership-checker review (2026-11-21)

The native owning-string-array boundary uses a fresh release build of revision
`fa2aa400422643593f09070c6cf9f200788c5216`. Its `@unique(param)` addition checks
exclusive pointer parameters at calls and rejects supported pointer escapes in
the body. This boundary exchanges owning array values and call-scoped C++
references, with no source raw-pointer API or exclusive-pointer parameter.
No `@unique` assertion is invented for those references. Existing RAII/move
contracts and file-wide ownership, bounds and initialization remain enabled.
The [executed record](verification/native-string-arrays.md) separates those
checks from reviewed external nonescape/until-copy promises. This review does
not claim configured C++ effects, regions or manual blocks are newly connected.

## Present compiler checks

The separate [analysis axis integration](verification/kenbi-analysis-axes.md)
now lets source functions, blocks and project settings require lock,
tagged-union and reference checks. The tested `--safety` source-effects probe
still returns `unverified` for C++.

The existing C++ compiler ownership gate remains mandatory before compilation,
with a deliberate double-free control. ASan/UBSan, Valgrind and LSan continue
to check exercised compiler and generated-program paths separately.

Koichiro's new `--safety` source-effects mode documents unresolved C++ implicit
construction/destruction/dispatch and indirect calls as unsupported rather than
silently pure. In this revision, `collectEffectFacts` records that unsupported
reason for every C++ translation unit; this is not limited to a particular STL
call. It therefore cannot replace the existing gate for the current
STL-based C++ frontend or hosted string runtime. No empty-effect contracts are
invented for `std::string`, allocation, destructors or unknown external code to
force acceptance. This is a documented capability boundary, not a diagnosed
Koichiro defect.

### Additional memory-region review

On 2026-10-01, revision `0fa8b6e5d4db773f9f4b14c45905b3d549e221fc`
was reviewed for `source-memory-regions.c.v1`, documented in Koichiro's
`docs/configured_memory_regions.md`. Contracts/protocols can define named
regions with properties; project configuration declares automatic-storage
placement and allocation contracts can declare their result region. Persistent
borrows may require region properties. Missing placement remains unverified;
a known region lacking a required property is a violation. This is relevant
to future DMA and driver buffer contracts, not to ordinary owning C++ values.

Neither a declaration nor a successful contract check establishes physical
DMA reachability, linker placement or an address-derived memory map. Global
storage placement, cross-region buffers and address-to-region inference are
outside this capability. No placement facts or empty region contracts are
invented for this frontend. The existing ownership gate uses this revision;
configured region verification is not yet connected to generated C++ or
manual blocks here.

### Additional MMIO register-map review

On 2026-10-01, revision `1b5506ee333738495f5f6a3c0ca1b463b98654d5`
was reviewed for `source-mmio-registers.c.v1`, documented in Koichiro's
`docs/configured_mmio.md`. Configured C analysis checks supported constant-address
volatile accesses against declared register addresses, access widths, read/write
permissions, reserved bits and write-one-to-clear/read-to-clear behavior.
Unknown addresses or unsupported value facts remain unverified. Register-map
accuracy is an external assumption that must be explicitly accepted.

Pomeranian's [fixed-address MMIO interface](cpp-mmio.md) now uses this
capability through a generated C translation unit. The build requires
configured evidence for each volatile access before compilation. Configured
analysis of pointer-variable accesses, barriers, ordering, device state
machines, DMA descriptors and general manual blocks remains open.

### Compiler stack-usage review

On 2026-10-03, revision `bf33786930a8d0af967276c40dd5a8b3948e4ed5`
was reviewed for `source-stack-usage.c.v1`, documented in Koichiro's
`docs/configured_stack_usage.md`. Declared GCC/Clang stack-usage reports bind to
source fingerprints and definition locations. Configured C analysis combines
frames along the deepest call path, explicit per-call overhead and external
callee stack contracts, then checks a profile's `maxStackBytes`. Recursion,
dynamic frames, missing/stale reports, unresolved calls and implicit calls leave
bounds unverified. Report accuracy is an explicit external assumption.

This is relevant to future driver stack budgets. It is not yet connected to
generated C++ or source manual blocks. The existing object audit checks individual
compiler-reported frames; it must not be described as a transitive stack bound.
No stack evidence or zero-cost contracts are invented for C++ library calls.
Interrupt nesting was not covered by that revision; its later extension is
described below. Thread stack allocation and WCET remain separate concerns.

### Interrupt stack-preemption review

On 2026-10-04, revision `18ae5162b6171f84c347663d51adae3f6e4f00da`
was reviewed for the interrupt extension in Koichiro's
`docs/configured_stack_usage.md`. Project configuration names interrupt
handlers, their priorities, hardware entry bytes and either non-nesting or
strict priority-based nesting. Configured C stack analysis adds the heaviest
admissible handler chain to an interrupted normal call path. A handler's own
bound adds only permitted higher-priority preemption; entry bytes are accounted
for when it interrupts another path, not inside its own function frame.

Missing or stale frame evidence and unresolved handler bounds leave the total
unverified. Priorities and hardware entry bytes are declared assumptions, not
inferred target facts. Interrupt-enable intervals, dynamic priorities, physical
stack allocation and execution-time bounds are outside this extension.

This is relevant to future driver and embedded stack profiles, but configured
verification is not yet connected to generated C++ or source manual blocks.
The current hosted compiler and boolean foreign adapters have no interrupt
contracts; none are invented to force acceptance. The ordinary ownership gate
uses this revision without claiming a configured interrupt-stack proof.

### External execution-time evidence review

On 2026-10-03, revision `90f85d1b1a9f9176d3dde7b3070b1a36ebcc1508`
was reviewed for `external-execution-time.v1`, documented in Koichiro's
`docs/configured_execution_time.md`. The configured checker can compare
`maxExecutionTime` against externally supplied static-analysis bounds tied
to the exact binary and source fingerprints, in the same declared unit.
Measurements are not treated as worst-case bounds; missing/stale evidence or
incompatible units leave the obligation unverified. Accepted bounds are
conditional on the declared external-analysis assumption.

This does not add Koichiro's own WCET analysis, response-time analysis, interrupt
or preemption bounds, or automatic composition of callee execution bounds.
No timing evidence is fabricated for the compiler or generated C++ here.
Fixed array shapes and source-loop guards remain separate from execution-time
proofs. This capability is reviewed for future target-specific integration,
not enabled as a verified manual-block or generated-program timing guarantee.

## Integration requirements for low-level and external APIs

When connecting configured verification, preserve function/block scope,
profile, accepted assumptions, compiler flags and target selection. Reject
`unverified` and `violation` results. Distinguish `conditional` from `verified`:
external contracts remain assumptions even when explicitly accepted. An unsafe
block must not suppress required verification.

Where external contracts are used, bind them to relevant parsed inputs and
external artifacts, compilation conditions and target requirements. Do not
infer actual linkage from a matching library file hash. Check these conditions
on each verification run rather than reusing a previous success.

Current manual-block lowering and configured C++ verification are not connected;
this document does not enable a new unchecked manual-memory path. Actual C
translation units are candidates for the configured mode once the integration
can preserve its evidence and diagnostics. An `extern "C"` function inside a
C++ translation unit does not remove the current C++ capability restriction.

Koichiro references reviewed: `docs/configured_effects.md`,
`docs/configured_recursion.md`, `docs/configured_async_borrows.md`,
`docs/configured_borrow_capacity.md`, `docs/configured_borrow_alignment.md`,
`docs/configured_contract_artifacts.md`,
`docs/configured_contract_compilation.md` and
`docs/configured_contract_target.md` in the referenced Koichiro revision.
The uncommitted additions are described in `docs/configured_storage_permissions.md`,
`docs/configured_access_capacity.md` and `docs/configured_access_alignment.md`.
Pointer assignment behavior is described in `docs/configured_pointer_bindings.md`.
Direct-access and do-while additions are documented in
`docs/configured_source_access.md` and `docs/configured_do_while.md`.
Capacity and alignment requirements are independent: an aligned one-past pointer
does not establish readable storage. API integrations needing both must preserve
both requirements and the tool's conditional assumptions. These new C analyses
do not remove the C++ translation-unit restriction described above.
