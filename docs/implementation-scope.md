# Implementation scope

## Status and boundary

This is a private incubation project. It is not a general Go transpiler and it
does not make a source-compatibility claim for arbitrary Go modules. Its
purpose is to establish the native backend that will later be integrated into
OnsenTamago. There is no public CLI, package API, release promise, or package
registry target in this repository.

The implemented pipeline under test is:

```text
portable Go package
  -> Go semantic check and profile audit
  -> generated Nim 2.2 source (`--mm:arc` hosted or `--mm:none` freestanding)
  -> C/C++ hosted artifact or freestanding C relocatable object
```

The low-level design adds a target-neutral typed IR and separate freestanding
Nim/direct-C backends. Target-profile version 3 provides the fail-closed runtime
contract, and F1 now emits an audited runtime-free scalar/fixed-array object.
Its product-neutral scalar ABI manifest/header is versioned and digest-bound.
F2a also emits a versioned, product-neutral typed-IR snapshot with normalized
types, function signatures, operations, entry symbol, and SHA-256 digest. The
current Nim emitter remains AST-driven; IR-driven loop/switch emission,
aggregate layout, hardware intrinsics, and target linking remain.
F2b provides a narrower implemented slice: bool and signed/unsigned fixed-width
expressions plus local declarations, assignments, and nested `if`/`else`,
including boolean logic, signed/unsigned
comparisons, Go-equivalent signed wrapping arithmetic, and fixed-width
division/remainder and shifts with deterministic invalid-input traps, are
emitted directly from serialized IR to C without invoking Nim.
The architecture and promotion gates are in
[low-level-backend.md](low-level-backend.md).

The minimum input semantics is Go 1.23. The OnsenTamago-aligned Linux AMD64
toolchain matrix covers Go 1.23, Go 1.26, and Go 1.27 with Nim 2.2. A module's
`go` directive from 1.23 through 1.27 is passed to Go type checking and recorded
in generated Nim and the profile report. Other operating systems,
architectures, and C/C++ toolchains remain separate target-matrix work; they
are not silently claimed by the first implementation.

## Product rule

The Go source is an input language, not an ABI promise. The compiler preserves
the portable profile's observable results and failure contracts; it does not
attempt to reproduce Go's garbage collector, goroutine scheduler, reflection,
or `unsafe` behavior.

Semantic equivalence takes priority over runtime implementation identity.
Generated code may use ARC, fixed arenas, static allocation, a different task
scheduler, direct C, whole-program analysis, or more efficient data structures
when those choices improve execution time, memory use, predictability, or
target portability. Those substitutions must not change a program's specified
observable result.

In particular, integer widths, conversions, wrapping behavior, shifts,
division, comparison results, floating-point edge cases, evaluation order,
alias-visible mutation, returned values, and specified failure boundaries must
remain Go-equivalent for every accepted construct. An optimization is accepted
only after differential tests compare it with independently handwritten Go;
performance improvement alone is not evidence of semantic correctness. When a
target cannot preserve the accepted semantics, the compiler must reject the
source or require an explicit target contract instead of silently changing the
result.

Every accepted construct must have all of the following before it is described
as supported:

1. A written source-to-Nim mapping in this document or a linked design note.
2. A positive fixture compiled and executed by Go and by generated Nim.
3. At least one rejection or boundary fixture where the construct has a
   meaningful invalid form.
4. An independent expected-result oracle. Generated Nim source must never be
   the expected implementation.

Unsupported input is a source diagnostic with a span and an actionable reason.
The compiler must reject it; it must not emit an approximate Nim translation.

OnsenTamago's implemented Go-compatibility contract registry is the
authoritative compatibility roadmap. The general Go 1.23 syntax matrix is a
secondary breadth diagnostic; it does not override OnsenTamago priorities.
Contract alignment and snapshot synchronization are defined in
[onsentamago-alignment.md](onsentamago-alignment.md).

## First executable profile: P0

P0 proves the parser/type-checker path, value semantics, and differential-test
harness. It accepts a single package in one Go module. Imports are limited to
other P0 packages in that module. No external or standard-library imports are
accepted in P0. Qualified imported calls include direct functions and explicit
conversions to accepted imported types; imported constants and direct value
methods use the same checked dependency object graph.

### Accepted declarations

- `const` declarations over booleans, integers, floats, and strings.
- Defined scalar aliases and aliases of accepted types.
- Structs whose fields are accepted value types.
- Functions and methods with accepted value parameters and results.
- Package variables only when initialized by a P0 constant expression.

### Accepted types

- `bool`.
- Fixed-width signed and unsigned integers: `int8`, `int16`, `int32`, `int64`,
  `uint8`, `uint16`, `uint32`, `uint64`, and `byte`.
- `float32`, `float64`, and `string`.
- Fixed-size arrays of accepted types.
- Structs and defined types composed recursively from the preceding types.

P0 intentionally excludes machine-width `int`, `uint`, and `uintptr` so target
width cannot change an accepted program's result.

### Accepted expressions and statements

- Literals, `iota` in constant declarations, fixed-array composite literals, identifiers, field selection,
  array indexing, and parentheses.
- Unary `+`, `-`, `!`, `^`; arithmetic, comparison, logical, bitwise, and shift
  operators where Go type checking permits them.
- Explicit conversions between accepted scalar types.
- Go-compatible integer-to-string conversion and hosted P1 byte/rune-slice to
  string conversion; dynamic string results remain outside strict targets
  until fixed-arena string storage is implemented.
- Predeclared `min` and `max` over accepted ordered fixed-width numbers,
  strings, and accepted defined types, including Go floating-point NaN and
  signed-zero behavior. Strict targets reject string comparison until a static
  comparison-length bound is configured.
- Calls to P0 functions and methods.
- Direct binding and invocation of noncapturing local function literals; these
  lower to environment-free Nim `nimcall` procedures. Strict target profiles
  reject them until their indirect call is included in the static operation
  bound rather than silently undercounting it.
- Local `var` declarations, assignment, return, `if`, `for`, value `switch`,
  `break`, labeled `break` over for/range/switch, `continue`, labeled
  `continue` over for/range, and switch `fallthrough` over accepted values.
- Fixed-array `range` with a blank index and optional value variable. The range
  expression is evaluated once and the array value is snapshotted before the
  first iteration.
- String `range` with a blank index, using Go-compatible UTF-8 decoding and one
  `RuneError` per invalid byte.

Evaluation order must match Go. A lowering that would duplicate a receiver,
index expression, or call must introduce a temporary in Nim.

### P0 rejection list

The following are deliberate source errors in P0: pointers, `new`, address
taking, slices, maps, interfaces, general function values, capturing closures,
explicit function-typed declarations, variadics,
generics, `nil`, `defer`, `panic`, `recover`, goroutines, channels, `select`,
general-element slice `range`, exposed machine-`int` range indexes, type
switches, non-control labels, `goto`, `unsafe`, reflection,
cgo, build tags, assembly,
and all imports outside the current P0 module.

## Ownership profile: P1

P1 adds heap values without introducing tracing collection. It uses Nim ARC and
the KoutenDB ownership model.

### Invariants

- Strong ownership forms an acyclic tree. Copying an owning reference retains;
  transfer consumes the source owner.
- Non-owning graph edges use a stable `WeakID` with arena, slot, and generation.
  A stale ID resolves to absence; it is never dereferenced as a raw pointer.
- Foreign and exported resources are opaque handles with an explicit close or
  release operation. Final destruction is a fallback, not an error channel.
- A C ABI boundary copies values or uses a manifest-declared owned result with a
  paired release operation. Go and Nim heaps never share a managed reference.

### Source representation

P1 does not infer a user's graph intent from arbitrary `*T` fields. An owning
edge, a weak edge, and an opaque handle must be declared in a compiler-owned
mapping or OnsenTamago metadata before code generation. Until the OnsenTamago
integration supplies that metadata, P1 accepts only compiler fixtures whose
ownership mapping is stored beside the fixture.

The compiler must reject a strong cycle, an unannotated escaping pointer, a
pointer hidden in an interface or closure, and a foreign call that may retain a
borrowed pointer. It must report the edge or call responsible for the failure.

### P1 scope

- Pointers and heap structs when ownership metadata is complete.
- Byte slices with explicit copy, borrow, or owned-result policy; shared-view
  `clear` zeroes the visible range and preserves nil, length, and capacity
  semantics. Built-in `copy` implements allocation-free overlap-safe copying,
  nil handling, and the returned element count for byte slices. Range with a
  blank index snapshots the descriptor length and reads values from the live
  backing store.
- Byte-slice to fixed-array value and pointer-view conversion, including
  defined source/target types, zero length, copy isolation, mutable aliasing,
  ARC-backed view lifetime, nil identity, and short-input failure.
- Maps only for accepted key/value ownership combinations.
- Explicit error values and status/out ABI errors.
- Generated C ABI shims, opaque handles, and exact-once release tests.

`WeakID` is not a transparent substitute for an arbitrary Go pointer. Any
translation that requires liveness to be checked changes the generated access
path and must be represented by an adapter rather than silently preserving a
`*T` API.

## Concurrency profile: P2

P2 introduces portable task contracts. It does not claim that Nim and Go have
the same scheduler.

- Go goroutines and channels lower only through a defined task/channel adapter.
- Nim may implement an adapter with threads, a thread pool, async execution, or
  a dedicated scheduler.
- Tests compare declared completion, result, error, cancellation, and ordering
  guarantees. They do not compare internal scheduling decisions.
- Data races are errors. Shared ARC values require atomic counts or an explicit
  ownership-transfer protocol.
- Raw goroutine, channel, and `select` constructs remain rejected until their
  portable adapter semantics and failure matrices are implemented.

## Imports and library mapping: P3

P3 allows imports only through a checked mapping table. Each mapping names the
Go API surface, its Nim implementation or adapter, ownership requirements, and
test fixtures. There is no fallback that translates arbitrary imported Go
source or links a Go runtime into the Nim artifact.

Candidate early mappings are pure-value APIs such as selected `strings`,
`bytes`, `sort`, and `encoding/json` operations. `reflect`, `unsafe`, cgo,
assembly, finalizers, and APIs relying on Go GC timing are permanently outside
the portable profile unless a separate explicit design changes that decision.

## Generated artifacts

For an accepted package the compiler produces:

1. Readable Nim source with source-location comments or a source map.
2. A profile report recording accepted mappings, rejected features, ownership
   edges, and target versions.
3. A native build artifact for the selected C or C++ backend.
4. When exporting APIs, a canonical C ABI manifest, header, and generated Go
   facade with lifetime documentation.

Generated files are test artifacts during incubation. They are not a stable
source format and must not become a public package API.

## Verification gates

Every implementation change runs the applicable gates below.

| Gate | Required evidence |
| --- | --- |
| Go baseline | Handwritten Go fixture compiles and emits the oracle result. |
| Translation | Accepted source emits Nim; rejected source emits the expected diagnostic. |
| Nim build | Generated Nim compiles with `--mm:arc` and the selected C or C++ backend. |
| Differential execution | Go and Nim executions match values, errors, mutations, alias/copy behavior, and declared ordering. |
| Ownership | Exact retain/release/destroy traces, strong-cycle rejection, stale-WeakID rejection, and leak/double-release tests pass. |
| Native safety | ASan, standalone LSan, UBSan, and Valgrind coverage runs for ownership-sensitive fixtures where the toolchain supports them. |

Tests must include normal paths, boundary values, malformed input, early return,
failure paths, nested calls, and a matrix over supported scalar widths. P1 and
later additionally require stale IDs, generation reuse, close/release retry,
and FFI callback lifetime cases.

## Integration gate

Do not move this implementation into OnsenTamago until all P0 gates pass and
P1 has one nontrivial ownership-sensitive workload with passing differential,
sanitizer, and leak checks. Integration location is internal to OnsenTamago;
there must be no separately supported `go-to-nim` library or public command.

## Memory-manager constraint

Hosted generated Nim builds use `--mm:arc`; the F1 Nim freestanding object uses
`--mm:none`, while the F2b direct-C object links no memory manager. ORC is outside the supported target
contract. Nim 2.2 ORC invokes cycle collection after an adaptive candidate-root
threshold and adjusts that threshold from previous collection effectiveness.
Collection timing, graph traversal cost, destruction timing, and peak retained
memory are therefore workload-history dependent. That cannot satisfy the
deterministic execution and bounded-memory contract required for strict
embedded, bare-metal, and hard-real-time targets.

The KoutenDB-style P1 policy is therefore ARC, rejected strong ownership cycles,
generation-checked weak IDs for non-owning links, and explicit lifetime rules at
foreign boundaries. This is the compiler's complete memory-management model;
product-specific allocator and worst-case execution-time limits remain target
deployment constraints. Accepted ownership-sensitive changes must pass the
native-safety matrix documented in [memory-management.md](memory-management.md).

The build-time mechanism for those deployment constraints is defined in
[embedded-target-profile.md](embedded-target-profile.md). Its phases cover a
versioned and hashed configuration, bounded containers, a fixed arena and
post-initialization allocation freeze, bounded-work analysis, and target-bound
WCET evidence. Version 3 additionally declares whether the artifact is hosted
ARC or runtime-free. The F1 freestanding core proves a single relocatable
object has no undefined runtime, allocation, exception, OS, or external-libc
symbols; unsupported source fails closed. Device startup, target linking,
MMIO, stack, and WCET evidence remain separate later gates. F2b independently
proves that its IR-driven direct-C object has the same symbol/runtime-free
properties without invoking Nim.
