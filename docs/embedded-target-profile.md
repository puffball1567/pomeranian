# Embedded target profile plan

## Current status

E1 is implemented with target-profile versions 2 and 3.
`BuildDirWithOptions` accepts a target-profile path, rejects unknown fields,
duplicate JSON keys, missing fields, zero and nonportable limits, inconsistent
capacity/work bounds, trailing JSON values, and nonportable target identifiers.
Equivalent JSON input is canonicalized to the same bytes and SHA-256 digest.

Version 2 remains canonical-compatible and implicitly selects the existing
hosted ARC environment. Version 3 requires an explicit runtime contract.
Hosted ARC version 3 builds are enabled. The F2a freestanding contract builds
an audited fixed-width scalar, fixed-array, and value-struct core as a
standalone relocatable C object and emits a digest-bound typed-IR snapshot.
Runtime-dependent source fails closed before emission and
cannot silently use ARC, Nim startup, external libc, or OS services. The
architecture and remaining gates are defined in
[low-level-backend.md](low-level-backend.md).

The resolved profile, canonical JSON, digest, and enforcement status are stored
in `profile.json`. The report lists individually enforced and pending limits;
`targetRuntimeContract` records the effective tuple, whether version 3 declared
it explicitly, and whether the selected backend can build it. An emitted
artifact therefore always has `buildable: true`; rejected source stops before
artifact creation.
`boundsEnforced` remains false until every strict-profile bound is active, so
selecting a profile cannot be mistaken for complete embedded enforcement. The
portable example is
[examples/embedded-target-profile.json](../examples/embedded-target-profile.json).
The freestanding example is
[examples/freestanding-target-profile.json](../examples/freestanding-target-profile.json).

```go
artifacts, diagnostics := compiler.BuildDirWithOptions(
    ctx,
    sourceDir,
    outputDir,
    compiler.BuildOptions{
        Backend: compiler.BackendC,
        TargetProfilePath: "examples/embedded-target-profile.json",
    },
)
```

Strict embedded and bare-metal builds will use a versioned target-profile file.
The file is selected at build time, validated before translation, canonicalized,
hashed, and compiled into the generated artifact. A strict build does not allow
individual limits to be overridden from the command line.

This layer complements the KoutenDB-style memory model. ARC, acyclic strong
ownership, weak IDs, and explicit resource release define who owns memory. The
target profile defines how much memory and work a particular device permits.

## Current version 3 schema

```json
{
  "version": 3,
  "target": "baremetal",
  "runtime": {
    "model": "hosted",
    "memoryManager": "arc",
    "operatingSystem": "required",
    "libc": "required",
    "startup": "nim",
    "exceptions": "enabled"
  },
  "memory": {
    "allocator": "fixed-arena",
    "arenaBytes": 262144,
    "maxStaticBytes": 524288,
    "maxStackBytes": 65536,
    "maxObjects": 1024,
    "maxSliceBytes": 4096,
    "maxMapEntries": 128,
    "maxOwnershipDepth": 32,
    "allowAllocationAfterInit": false
  },
  "execution": {
    "maxLoopIterations": 10000,
    "maxOperationBudget": 120000
  }
}
```

The hosted tuple above is exact. The freestanding tuple is likewise exact:
`model=freestanding`, `memoryManager=none`, `operatingSystem=none`,
`libc=none`, `startup=external`, and `exceptions=disabled`. Mixed tuples are
configuration errors rather than backend guesses.

`arenaBytes` is the native dynamic-allocation arena. `maxStaticBytes` bounds
the linked ELF writable-load footprint, including that arena, fixed metadata,
generated globals, and writable linker/runtime sections. `maxStackBytes`
declares the separate stack budget enforced for known compiled call paths by
E4 analysis; unresolved platform/runtime paths remain named in the report.

All limits are unsigned integers with explicit units. Unknown fields, missing
strict-profile limits, duplicate keys, unsupported allocator names, and values
that cannot be represented by the target are build errors. Version 2 and 3
numeric limits are positive and no larger than `uint32`. Target names use
portable ASCII letters, digits, `.`, `_`, and `-`.

## Build contract

The build selects one profile file. The compiler will:

1. parse and validate the versioned schema;
2. serialize a canonical representation and calculate its digest;
3. validate that the selected backend implements the exact runtime contract;
4. audit the accepted Go subset against the configured bounds;
5. emit code with the runtime contract and limits compiled as constants;
6. emit runtime guards where a value cannot be proven statically;
7. record the resolved limits, digest, and calculated resource requirements in
   the profile report.

The CLI may select a profile path but will not override individual strict
limits. This prevents an otherwise identical source build from silently
changing its memory or execution contract.

## Implementation phases

### E1: Schema and reproducible report — implemented

- Add target-profile parsing, validation, canonical serialization, and digest.
- Preserve the current hosted ARC behavior when no embedded profile is selected.
- Require every strict profile field and reject unknown input.
- Include the complete resolved profile and digest in generated reports.
- Require version 3 runtime dependencies as a single valid hosted or
  freestanding tuple and reject mixed dependencies. Implemented.

Acceptance requires deterministic report bytes, malformed-input diagnostics
with source paths, and tests proving that CLI selection cannot mutate limits.

### F1: Runtime-free scalar object — implemented

The freestanding C path accepts a deliberately narrow core of booleans,
fixed-width integers, fixed arrays, value structs, direct calls, and statically
bounded structured control flow. It emits Nim with no memory manager, no main,
standalone OS selection, externally callable procedures, and no accepted
exception path. Package variables, imports, methods, managed references,
dynamic indexes and other unsupported runtime-dependent forms are source
diagnostics. Fixed-width division/remainder and shifts are accepted with
deterministic zero-divisor/negative-count traps, Go's signed minimum-value
exception, arithmetic right shift, and wide-count behavior.

The build partially links the generated module object with artifact-local
freestanding `memcpy` and `memset` implementations; it does not link Nim's
system object. The final AMD64 ELF relocatable object must globally define the
selected `Result` function, have zero undefined symbols, and contain no mutable
data or BSS. Section sizes and that symbol audit are written to
`nativeFreestandingEvidence`. A C host harness compares
the result with an independent handwritten Go oracle. Valgrind, ASan, and
UBSan pass; standalone LSan builds and is explicitly skipped under the current
`ptrace` environment. Target layout, section placement, MMIO/barrier
intrinsics, linker scripts, startup objects, device stack/WCET evidence, and
freestanding dynamic storage remain later phases, so `boundsEnforced` remains
false.

Every successful F1 build additionally emits a version 1
`freestanding-abi.json` and matching `freestanding-abi.h`. The manifest is
product-name neutral and binds the target-profile digest, runtime tuple, object
format/architecture, `cdecl` entry symbol, and its Go/Nim/C fixed-width result
type, bit width, and signedness. Its own SHA-256 digest is stored in
`profile.json`. The current fixture exercises a named Go `Word` over `uint32`,
whose external C representation is `uint32_t`; table tests cover all signed and
unsigned 8/16/32/64-bit mappings. Aggregate layout remains pending.

### F2a: Typed-IR snapshot — implemented

Every successful freestanding build emits a version 3
`freestanding-ir.json`. It normalizes the current accepted types, function
signatures, backend symbols, typed operations, executable scalar expressions,
local statements, conditional branches, and ABI entry without embedding a product
name. `profile.json` records its SHA-256 digest, type, function, and
operation counts and rejects an IR/ABI entry mismatch. Unit tests pin all
accepted fixed-width scalar IDs, named/array/struct composition, deterministic
encoding, and the operations exercised by the handwritten-Go oracle fixture.
That fixture pins 2 declared types, 2 functions, 76 typed operations, and
digest `sha256:0f94170d0f03b25ea143a3df4ac3da327ec85091756c9284890cc82e40f92843`
under both tested Go toolchains.

This phase deliberately does not claim that Nim code generation is IR-driven.
The Nim emitter still reads the checked Go AST; direct C consumes only the
documented executable scalar subset.

### F2b: Direct-C scalar conditional functions — implemented

Selecting `BackendDirectC` with the exact freestanding runtime tuple emits
`generated.c` from the serialized IR and compiles it without invoking Nim. The
implemented slice accepts bool, signed/unsigned fixed-width integers, named forms,
constants, parameters and locals, unary/binary operators, explicit conversions,
direct calls, and a body of local `var`/`:=` declarations, single-target
assignments, nested `if`/`else` statements, and one final top-level return.
Boolean support includes logical
not, short-circuit `&&`/`||`, equality, and signed/unsigned ordered comparisons, with
`uint8_t` at the external ABI. Signed addition, subtraction, multiplication,
unary signs, complement, and signed/unsigned conversions use unsigned bit
arithmetic and explicit range-safe signed reconstruction, preserving Go wrap
behavior without C signed-overflow undefined behavior. Division and remainder
use the same bit-oriented rule, including Go's minimum-value division by `-1`;
zero divisors trap without a runtime dependency. Shift helpers operate only on
unsigned bit patterns, reconstruct arithmetic signed right shifts, return Go's
results for counts at or above the width, and trap negative counts.
`else if` chains and identifier parallel assignments without discard normalize
to existing nested-if/scalar rules. These compositions have adapter/emitter
checks, not a new native Direct-C matrix. `if` initializers, returns inside
branches, loops, switches, and `discard` remain rejected.

The unsigned fixture's handwritten Go, generated Nim object, and direct-C
object independently produce `682`. Its IR
pins 6 functions and 47 inventory operations with digest
`sha256:d319c81e4c86dc6a3b9ab4fc4526d71619c64e58cc4b7a7976afcc1aab72cf69`;
the emitted C source pins digest
`sha256:aab828f45ec741fb492cc396a9ae9d8e7a5d951bce6df112acf27fd504b35715`.
The final ELF relocatable has no undefined symbols or mutable data/BSS.

The boolean fixture independently produces `1` in handwritten Go, generated
Nim, and direct C. Its IR pins 1 named type, 15 functions, and 104 inventory
operations with digest
`sha256:221744002a665e95010305c67ceb9dca3b78264aadea9201ea920da32a1ff70c`;
the emitted C source pins digest
`sha256:a51f902cd3f1cb349aa86e8b7effcedb1655056a939428abf2b71e0b0e6a691e`.
Its relocatable object has the same zero-undefined-symbol and zero-data/BSS
properties.

The signed fixture independently produces `97553` in handwritten Go, generated
Nim, and direct C. It covers signed overflow at 8/16/32 bits, minimum-value
negation, complement, widening, signed/unsigned conversion, signed and unsigned
division/remainder, negative remainders, the minimum divided by `-1`, signed
left/right shifts, named and unsigned values, and counts beyond the width. Its
IR pins 1 named type, 20 functions, and 144 inventory operations with digest
`sha256:3f1cb516d03f7ee9a7f99eba0b9db5da367aee78179c2ad13b2658bf77ba8c9d`;
the emitted C source pins digest
`sha256:9a33bfbfe8781b529d0d48478eea1f62a0f00398425a189417a5e361af537125`.
Its relocatable object likewise has no undefined symbols or mutable data/BSS.
A fourth fixture independently produces `15` in handwritten Go, generated Nim,
and direct C. It proves zero-initialized `var`, initialized `:=`, reassignment,
local reads, a direct call, and a final conversion/return. Its IR pins 1 named
type, 2 functions, and 14 inventory operations with digest
`sha256:ab3398fc067b4363a5a7d67a42f7a29284c6578974552e5a67ebab9b02a5b402`;
the emitted C source pins digest
`sha256:738d858c31608ef9cb7995881d7f96fd77e4a98770a8d47e45b2fe1483051e55`.
Only the required signed-width helper is emitted, and its relocatable object has
no undefined symbols or mutable data/BSS.
A fifth fixture independently produces `177` in handwritten Go, generated
Nim, and direct C. It covers both arms of `if`/`else`, assignment to an outer
local, and an `if` without `else`. Its version 3 IR pins 1 named type, 3
functions, and 32 inventory operations with digest
`sha256:b20fa6cc015e07c81d0d06c1633b927f01991d2d8604392ca977793a7c1bfd25`;
the emitted C source pins digest
`sha256:02f72c3dcf5c119adb5dfcb5f6e009274d9f9ca4affef9009a658490732971b2`.
Its relocatable object likewise has no undefined symbols or mutable data/BSS.
A separate failure fixture proves that handwritten Go panics on a zero divisor
and both generated freestanding objects terminate through their deterministic
trap rather than returning an invented value.
A second failure fixture proves the corresponding negative-shift-count panic
versus deterministic freestanding trap behavior.

### E2: Bounded container lowering — implemented

`maxSliceBytes` and `maxMapEntries` are passed to Nim as compile-time constants.
Strict byte slices use fixed-length array storage instead of `seq`. Strict
bounded maps use fixed key/value/occupied arrays with bounded linear lookup
instead of `Table`, so they do not grow or rehash. Constant `make` capacities or
map hints above the selected profile are rejected at their Go source locations.
Data-dependent byte-slice capacity, map hints, and insertion of a new key are
guarded by the ARC runtime. Updating an existing key at capacity remains valid,
and deleting a key clears its key/value references and makes one entry
available again.

Handwritten Go and bounded generated Nim match for the byte-slice and bounded-map
fixtures below their limits. A separate bounded runtime fixture covers exact
capacity, slice/map overflow, oversized map hints, replacement, deletion and
slot reuse under ASan, standalone LSan, UBSan, and Valgrind. The current test
runner records LSan as an environment skip under `ptrace`.

In a strict native build, the fixed backing objects are ARC `ref` values whose
allocation is served by the E3 fixed byte arena. The portable differential
tests may run the same bounded lowering without activating the native arena so
Go/Nim behavior can be isolated from target exhaustion behavior.

- Add fixed-capacity byte-slice backing storage for strict targets. Implemented;
  strict native allocation uses the E3 arena.
- Add a bounded scalar-map implementation with a compile-time entry limit.
  Implemented; strict native allocation uses the E3 arena.
- Reject a statically oversized `make`; guard data-dependent sizes at runtime.
- Make capacity exhaustion an explicit target-profile failure contract.
- Use `maxMapEntries` to bound read-only map-range work.
- Use the compile-time array length, rather than a configurable container
  maximum, to bound fixed-array and pointer-to-array range work.

Below all limits, handwritten Go and generated Nim must remain differentially
equivalent. Boundary and over-limit behavior is tested separately as an
explicit embedded-target contract rather than presented as ordinary Go
semantics.

### E3: Fixed arena and initialization freeze — implemented

Strict builds now pass `maxObjects` and `allowAllocationAfterInit` to the Nim
runtime as compile-time constants. WeakID and exported opaque-handle arenas use
fixed slot and free-list arrays, reject exhaustion deterministically, clear
released values, reuse released slots, and advance generations so stale IDs
remain invalid. These arrays contain no `seq` growth in a strict build.

Strict native builds also compile an artifact-local C allocator with exactly
`arenaBytes` bytes of aligned static storage. Nim ARC retains control of ref
headers, reference counts, destruction, and final release; its native dynamic
allocation calls are routed to the fixed arena. The allocator uses
deterministic first-fit allocation, split/coalesce on release, a global live
allocation limit from `maxObjects`, and fail-fast errors for byte or object
exhaustion. It exposes live and high-water byte/allocation counters. The arena
source is emitted beside the generated Nim source and is built for both the C
and C++ backends.

When `allowAllocationAfterInit` is false, generated code performs a one-way
freeze after all translated Go `init` functions and before `main` or external
entry-point use. New byte slices, maps, owned objects, WeakID registrations,
export handles, and foreign-resource wrapper handles are then rejected. The
freeze state cannot be reset through the runtime API.

The hosted strict-runtime fixtures cover metadata exhaustion, release, slot
reuse, stale-generation rejection, each freeze path, native arena release to a
zero-live baseline, byte/object high-water marks, and deterministic
`arenaBytes`/`maxObjects` exhaustion. The fixed arena path runs under ASan,
standalone LSan, UBSan, and Valgrind. ASan, UBSan, and Valgrind pass in the
current environment; standalone LSan builds but is recorded as skipped because
the test runner uses `ptrace`.

After linking, the build reads the ELF program headers and sums every writable
`PT_LOAD` segment's memory size. This includes `arenaBytes`, WeakID and
export-handle arrays, generated globals, and other writable static sections.
The value and segment count are recorded in `nativeMemoryEvidence`; a value
above `maxStaticBytes` rejects the build. The report therefore marks
`staticMetadataIncluded: true`.

E3 native memory enforcement is implemented. ELF writable-load measurement
does not include stack; E4 records compiled stack separately. Overall
`boundsEnforced` stays false while external callee/runtime stack contracts and
target WCET evidence remain incomplete. The final device link must be measured
again in E5 because target linker scripts and runtime sections can differ from
the Linux AMD64 simulation.

- Route compiler-owned managed allocations through a fixed arena. Implemented
  for strict native dynamic allocations.
- Preallocate weak-ID, opaque-handle, map, and slice metadata from declared
  maxima. WeakID and export-handle slot metadata are implemented; object bodies
  remain pending.
- Implement `allowAllocationAfterInit: false` as a one-way arena freeze.
  Implemented for current compiler-owned allocation entry points.
- Report exact static arena reservations and remaining dynamic headroom.
  Dynamic capacity, runtime high-water counters, linked ELF writable-load
  bytes, and known compiled call-path stack bytes are implemented.
- Reject source whose provable requirement exceeds the configured arena.

Acceptance requires deterministic allocation-failure tests, exact release and
slot-reuse checks, arena high-water reporting, and ASan, LSan, UBSan, and
Valgrind coverage on the hosted simulation of the arena.

### E4: Bounded work analysis — in progress

Strict builds now require each ordinary `for` loop to use a canonical induction
variable with a constant start, monotonic constant step, and a supported
comparison. Constant limits are evaluated exactly. `len`/`cap` of a byte slice
use `maxSliceBytes` as their worst-case limit, while scalar-map `range` uses
`maxMapEntries`. Byte-slice range also uses `maxSliceBytes`; fixed-array and
pointer-to-array range instead use their exact compile-time length. The
analysis rejects body mutation of the induction variable,
unsupported direction/comparison combinations, integer wraparound before loop
exit, and a proven bound above `maxLoopIterations`.

String range uses the exact decoded rune count for a constant expression.
Dynamic strings are rejected in strict profiles because target-profile version
2 has no maximum UTF-8 byte-length field; hosted P0 retains full string range.
String slicing is rejected for the same explicit reason: without a configured
maximum byte length, neither copy work nor result capacity has a finite
profile-derived bound. Hosted P0 retains Go-compatible raw-byte slicing.
String indexing performs no length-proportional work or allocation. Its fixed
conversion, bounds checks, and raw-byte read produce a pinned return-only work
bound of 5; budget 4 is rejected before Nim emission.
String `len` similarly reads stored byte length without decoding or allocation.
Its pinned return-only work bound is 2, and budget 1 is rejected.
Rune literals are compile-time integer constants and add no dynamic work or
allocation beyond the containing statement. The canonical return-only fixture
has an exact bound of 1, and a profile budget of 0 is rejected.
`iota` is likewise resolved entirely at compile time. Its canonical
return-only strict fixture has an exact operation bound of 1 and introduces no
runtime state, allocation, loop, or hidden counter.
Labeled `break` and `continue` do not reduce a strict target's proof
optimistically: every statically possible iteration of the labeled loop body
is still charged. Separate canonical nested-loop fixtures for each branch form
both record a bound of 61 operations and reject a profile budget of 60, proving
that neither label wrapper can hide its body from the work analysis.
Constant integer-to-string conversions are likewise folded to string literals;
the canonical return-only fixture has an exact bound of 1. Dynamic forms have
a fixed maximum UTF-8 result length of four bytes, but are still rejected in
strict profiles because the current generated result uses Nim's ARC heap rather
than the profile-sized fixed arena. A small finite size is not treated as proof
that all allocation obeys the target memory contract.
Byte-slice-to-string conversion is rejected for the same storage reason. Even
though `maxSliceBytes` bounds the copied length and work, the current result is
an ARC heap string rather than a fixed-arena object; the compiler does not
misrepresent a length bound as an allocation-source proof.
Rune-slice-to-string conversion is also hosted-only. A strict target needs a
dedicated maximum rune-element count, a derived four-byte-per-element output
bound, and fixed-arena result storage; `maxSliceBytes` is not reused as an
ambiguous element limit.

Each function receives a deterministic `workBounds` report entry containing
`maxSingleLoopIterations`, `localOperationBound`, and `entryOperationBound`.
The abstract model charges one unit for an ordinary statement, one each for
loop condition and post, selects the more expensive `if` branch, and multiplies
nested-loop work. It expands statically resolved callees through the acyclic
call graph, including same-module imports. An entry bound above
`maxOperationBudget` is a translation error. Direct and mutual recursion within
a package are rejected for strict targets; hosted builds retain their previous
behavior.

Fixed bounded-map lookup, assignment, deletion, clearing, and creation are
charged from `maxMapEntries`; insertion includes both the existing-key and
free-slot scans. Byte-slice creation and manifest-requested slice copies are
charged from `maxSliceBytes`, as is `clear` over a byte slice's visible range.
Built-in byte-slice `copy` adds four fixed checks and four abstract operations
per possible byte (loop condition, read, write, and increment), so a return-only
copy with `maxSliceBytes: 5` has the pinned statement-inclusive bound 25.
Byte-element `append` charges fixed growth checks, up to `maxObjects` arena
blocks for a new backing, and four abstract operations per possible copied
byte. With `maxSliceBytes: 5` and `maxObjects: 64`, the pinned return-only bound
is 90; a budget of 89 is rejected before Nim emission.
Slice-spread append additionally charges a second `maxSliceBytes`-bounded
source move. With the same limits its pinned return-only bound is 111, and a
budget of 110 is rejected. String-spread append uses the same conservative
source-byte bound and has the same pinned 111/110 boundary; its runtime length
check occurs before addition and rejects any result beyond `maxSliceBytes`.
Byte-slice composite literals have a statically known length. The compiler
rejects a literal longer than `maxSliceBytes`, then charges one arena scan,
zero initialization, and each explicit assignment. With length 4 and
`maxObjects: 64`, the pinned return-only bound is 73 and budget 72 is rejected.
Map copies include the fixed-table traversal and
the worst-case insertion scans for every live entry. Every `new`, slice backing,
or map backing allocation also charges up to `maxObjects` fixed-arena blocks.

Ordered integer `min` and `max` charge one bounded comparison per additional
argument. Floating-point forms charge the NaN, ordering, equality, zero, and
sign-bit checks emitted by the helper. String forms are rejected in strict
profiles because the current schema has no maximum compared-string-length
field; hosted P0 still supports them.
Byte-slice to fixed-array value conversion charges one length check plus a
fixed per-element copy cost derived from the compile-time array length. The
target length therefore appears directly in `workBounds`; no runtime-dependent
loop bound is assumed. Pointer-view conversion retains the existing ARC
backing without allocation or copying and charges only its fixed length check.
These deliberately conservative charges correspond to the generated runtime,
not the average hosted implementation.

Weak-field stores and resolutions use fixed costs matching the longest branch
through the indexed WeakID adapters. Allocating a type that can be weakly
referenced additionally charges registration. Replacing an owned pointer field
charges up to `maxObjects`, because releasing the previous edge can synchronously
destroy that many live objects. `maxOwnershipDepth` separately bounds the stack
depth of that destruction.

For public C exports, `abiWorkBounds` records each generated value, constructor,
method, and handle-release symbol. The bound includes the translated function,
handle registration/resolution/release, adapter checks, and a possible
`maxObjects` destruction cascade on final handle release. The same
`maxOperationBudget` rejection applies to these actual external entry points.

A bodyless or otherwise unverified direct function call is never assigned a
zero cost. Strict translation rejects it with a missing-operation-contract
diagnostic, including when such a function is exposed through the C ABI. This
is the fail-closed behavior until a later profile version defines foreign body
operation and stack contracts.

The validator also computes the longest path through owned pointer fields in
the already cycle-free ownership graph. The path counts the root object and is
reported as `maxOwnershipDepth`; weak edges do not extend it. A value above the
profile's `memory.maxOwnershipDepth` rejects translation, bounding synchronous
ARC destruction depth by construction. Foreign function-body contracts and
full external/runtime stack contracts remain E4 work. The report keeps
`boundsEnforced: false` so the partial resource proof cannot be mistaken for
entry-point WCET evidence.

Strict native compilation adds GCC stack-usage and call-graph instrumentation.
Translated procedures are emitted as stable, non-inlined analysis symbols so
every reported function has a compiled frame. Public C ABI adapter symbols are
also roots. `nativeStackEvidence` expands known compiled callees, records
per-entry and maximum path bytes, and rejects a maximum above
`memory.maxStackBytes`. Compiler/runtime calls without a body in the generated
call graph are listed as unresolved, portable symbol names and set
`externalStackPolicyNeeded: true`. Their stack, interrupt stack, and device
startup stack require a target integration contract; consequently the broader
`stackBoundEnforced` and `boundsEnforced` flags remain false.
Analysis symbols are an implementation detail and are not part of the supported
C ABI; only names in the generated ABI manifest and header are public entry
points.

- Require loops to have a statically proven bound or an explicit generated
  operation budget. Canonical loops are implemented; runtime-budget fallback
  remains pending.
- Reject recursion unless a target profile and mapping provide a verified depth
  bound. Strict-target rejection is implemented.
- Bound destructor cascades with `maxOwnershipDepth`. Implemented from the
  acyclic owned-field graph.
- Charge map probes, range iterations, allocation scans, ownership copies,
  WeakID operations, and public C ABI adapters against the documented operation
  model. Implemented; uncontracted foreign bodies are rejected while their
  future contract schema remains pending.
- Fail translation when the declared per-entry-point budget cannot cover the
  proven worst case.

An operation budget is deterministic but is not itself a wall-clock guarantee.
The report exposes the bound needed for target-specific timing analysis.

### E5: Target WCET evidence

- Generate a per-entry-point worst-case operation and resource manifest.
- Compile with the exact target compiler, CPU, clock, allocator, and interrupt
  policy used by the device.
- Measure and analyze worst-case execution time on the target or an accepted
  timing model.
- Bind the resulting evidence to the source, target profile digest, compiler
  version, and native build configuration.

This final phase is device-specific. It does not change the KoutenDB ownership
model or introduce ORC.

## Verification matrix

Each phase must retain the existing gates:

- handwritten Go versus generated Nim for behavior below configured limits;
- precise rejection diagnostics for source that cannot satisfy a strict bound;
- deterministic boundary and exhaustion tests for the embedded contract;
- ARC-only generated builds;
- ASan, standalone LSan, UBSan, and Valgrind checks for every new ownership or
  allocator path;
- explicit reporting of unavailable-tool or `ptrace` skips.

TSan becomes part of this matrix only when a supported target introduces shared
memory concurrency.
