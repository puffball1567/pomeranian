# P1 ownership contract

P1 adds explicit ownership information; it never infers graph intent from Go
pointer spelling. A fixture opts into P1 with an `ownership.json` file stored
beside its Go source. Version 1 has this shape:

```json
{
  "version": 1,
  "profile": "P1",
  "types": {
    "Document": { "fields": { "Root": "owned", "Payload": "owned" } },
    "Section": { "fields": { "Owner": "weak" } }
  },
  "functions": {
    "Attach": {
      "params": { "document": "borrow", "section": "transfer" }
    },
    "NewDocument": { "results": ["owned"] },
    "Checksum": { "params": { "data": "borrow" } },
    "Snapshot": {
      "params": { "data": "copy" },
      "results": ["owned"]
    },
    "Checksum32": {
      "export": { "name": "gtn_checksum32" }
    },
    "Document.Count": { "receiver": "borrow" }
  }
}
```

Every pointer field requires `owned` or `weak`. Every pointer parameter and
pointer receiver requires `borrow` or `transfer`; every pointer result requires
`owned`, `borrow`, or `weak`. A `[]byte` field and result require `owned`; a
`[]byte` parameter requires `borrow`, `copy`, or `transfer`. Policies on other
values, missing source members, missing policies, and unknown manifest fields
are errors.

A compiler-owned foreign declaration can add a `foreign.retains` list. Every
listed pointer or byte-slice parameter must use `transfer`; retaining a
`borrow` is rejected at the declaration span. This prevents an adapter from
silently extending a borrowed Go/Nim lifetime.

The validator constructs the directed graph of `owned` fields and rejects a
cycle at the edge that closes it. Weak edges do not participate in strong
reachability. The profile report is deterministic and lists each checked edge.

## Weak IDs

The Nim runtime represents non-owning edges as three integers:

```text
WeakID = (arena, slot, generation)
```

Registration may reuse a free slot only after incrementing its generation.
Resolution checks the arena, slot bounds, generation, and live value before it
returns anything. Unregistering is idempotent: an already stale ID returns
failure and never enters the free list twice.

Typed adapters may convert a successfully resolved entry back to an ARC
reference. The arena exposes only an opaque pointer after all liveness checks;
stale IDs are never cast or dereferenced. P2 must add synchronization before
the arena can be shared between threads.

## Source lowering

`CompileDir` selects P1 when the root package contains `ownership.json`. The
current lowering accepts pointers to named structs in that root package:

- a Go named struct remains a Nim value `object`, while `*T` maps to `ref T`;
- `new(T)` calls a generated allocator and registers objects that are weak-edge
  targets;
- an `owned` field stores the ARC reference directly;
- a `weak` field stores `WeakID`, and every read passes through a typed resolver;
- assignment of `nil` clears an owned edge or writes an empty weak ID;
- a `transfer` argument is emitted with Nim `move`, consuming the source;
- `borrow` arguments and receivers are passed without changing graph ownership;
- destructors unregister weak targets before recursively destroying managed
  strong fields.

Pointer targets in imported packages, explicit dereference, address taking,
and composite pointer literals remain rejected. They need separate mappings
rather than an approximation of Go pointer behavior.

## Byte buffers

P1 maps `[]byte` to a `GoSlice[uint8]` descriptor containing a shared backing
store, start offset, length, and capacity. Descriptor assignment and two- or
three-index slicing preserve Go aliasing: mutation through a view is visible to
other views of the same backing store. The runtime checks index and slice
bounds before touching storage, and a zero descriptor preserves nil-slice
identity.

The current lowering accepts `make([]byte, length[, capacity])`, indexing,
assignment, `len`, `cap`, `clear`, `copy`, nil equality, and two- or
three-index slicing. `clear`
zeroes the visible range through the shared backing store, preserves length and
capacity, updates aliases, and is a no-op for nil. At a call,
`borrow` shares the descriptor, `copy` clones the visible byte range, and
`transfer` consumes the generated Nim owner. An `owned` result returns its own
managed descriptor. Runtime tests cover alias mutation, clone isolation,
non-zero view capacity, nil slicing/clearing, alias-visible clearing, and
fixed-width integer make arguments. Byte-slice `range` evaluates and copies the
descriptor once: later descriptor reslicing does not change the iteration
count, while backing-store mutations are visible to later value iterations.
Blank-index/value and no-variable forms, nil slices, `break`, and `continue`
are directly Go/Nim gated. Value variables support both `:=` declaration and
`=` assignment to existing identifiers. Exposing the index remains rejected
because Go gives it machine type `int`.

Built-in `copy(destination, source)` accepts a byte-slice destination and either
a byte slice or string source, including local defined types. It returns the
shorter visible length and is a no-op for nil or empty operands. Slice sources
preserve Go's `memmove` behavior for overlapping views by copying backward only
when the destination begins inside the source range. String sources copy raw
bytes without UTF-8 decoding, including invalid UTF-8. Neither path allocates
temporary storage. Differential cases pin distinct backing stores, both
overlap directions, shorter operands, returned and discarded counts,
left-to-right exactly-once operand evaluation, nil slices, and defined types.
General element slices remain rejected.

Byte-element `append` accepts one or more byte values. When the existing
capacity is sufficient, the returned descriptor shares the backing store while
the original descriptor keeps its length. Growth allocates a new backing,
copies the visible prefix, and leaves aliases on the old backing. Nil and local
defined byte slices, multiple elements, and left-to-right exactly-once
evaluation are directly Go/Nim gated. The concrete growth capacity is not an
oracle because Go deliberately leaves it implementation-dependent; sufficient
capacity, values, length, and alias behavior are gated.

Slice-spread `append(destination, source...)` uses the same growth contract. If
capacity is sufficient and the descriptors overlap, it selects forward or
backward copying so unread source bytes are preserved. Growth copies the
destination prefix and evaluated source descriptor into a new backing. Nil and
empty sources, distinct backing, both overlap directions, defined slices, and
operand evaluation order are directly gated.

Go's special `append(destination, source...)` form for a string source accepts
a byte-slice destination and reads the immutable string as raw bytes. It does
not decode UTF-8, so invalid byte sequences are copied unchanged. Capacity
reuse, growth isolation, nil and empty operands, local defined byte-slice and
string types, and left-to-right exactly-once operand evaluation are directly
Go/Nim gated.

Converting an ordinary or local defined byte slice to `string` or a local
defined string type copies exactly the descriptor's visible byte range into a
new ARC-managed string. The bytes are not decoded or normalized, so invalid
UTF-8 is preserved. Subsequent mutation of the slice backing cannot change the
string, nil and non-nil empty slices both produce an empty string, and the
source expression is evaluated once. Strict targets reject this conversion
until generated result strings allocate from the fixed arena.

Hosted P1 additionally maps `[]rune` and local defined rune slices to
`GoSlice[int32]` for string conversion. Slice parameters and results use the
same explicit borrow/copy/transfer/owned policy checks as byte slices. Each
rune produces Go-compatible UTF-8, with negative, surrogate, and out-of-range
values replaced by `U+FFFD`; conversion copies the visible range and does not
retain the slice backing. Strict profiles reject rune slices because
`maxSliceBytes` cannot safely stand in for both an `int32` element bound and a
maximum encoded output size.

Byte-slice composite literals allocate one `GoSlice` backing with length and
capacity fixed by the highest explicit or implicit index. Empty literals remain
non-nil, missing indexes retain zero bytes, and positional, keyed, and implicit
elements are assigned in Go source order. Each literal owns independent
storage. Strict profiles compare the static literal length with
`maxSliceBytes` before Nim emission and charge the single backing allocation,
zero initialization, and explicit assignments.

General element slices,
and range over broader element slices remain rejected until each has a precise
lowering and differential coverage.

Local defined byte-slice types use the same descriptor and ownership rules as
`[]byte`. Differential coverage includes `make`, indexing, ownership-copy
adapters, alias-visible `clear`, nil comparison, and nil switch cases. Type
checking still preserves Go's distinction before the generated Nim alias is
emitted.

Go's value conversion from an accepted byte slice to `[N]byte` or a defined
fixed-array type copies the first `N` bytes into an independent Nim array. The
pointer form `(*[N]byte)(slice)` lowers to an ARC-backed `GoArrayView` that
retains the original storage and start offset without allocating or copying;
mutations remain visible through the slice and view. Zero-length conversion
preserves the distinction between nil and non-nil empty slices, and a source
shorter than `N` fails before reading storage. General element slices remain
outside P1 because their byte-size budget needs an element-layout contract.
Range over that pointer view evaluates the descriptor once and reads each
element from the live backing store, matching Go's distinction from the value
snapshot used by fixed-array range. The source-level index must currently be
blank because its Go type is machine-sized `int`.

## Scalar maps

P1 maps `map[K]V` to `GoMap[K, V]`, whose ARC-managed descriptor owns a shared
Nim table. Assignment preserves Go aliasing, missing-key reads return the value
type's zero value, and a nil map permits reads but rejects writes. `make`, an
optional size hint, indexing, assignment, `len`, and nil equality are lowered.
Comma-ok indexing returns the value and presence flag without performing two
lookups. `delete` removes an existing key and is a no-op for missing keys or a
nil map. `clear` empties a live map and is also a no-op for nil. Because Go
treats the `make(map, size)` argument as a hint, a runtime negative hint is
normalized to zero rather than rejected.

Keys are limited to `bool`, fixed-width integers, strings, and fixed arrays
recursively composed from those key types. Values may also use `float32` or
`float64`. Float keys are deliberately excluded because their NaN behavior
needs a separate equivalence matrix. Map fields and results
require `owned`; parameters require `borrow`, `copy`, or `transfer`. `copy`
clones the table, while descriptor assignment and `borrow` share it.

Local defined maps with the same accepted key/value shapes use the same
runtime. Their differential fixture covers `make`, indexing, comma-ok lookup,
read-only `range`, ownership-copy adapters, alias-visible `clear`, nil
comparison, and nil switch cases.

The checked fixture first compares handwritten Go with generated Nim against
one independent oracle, then runs the generated artifact under ASan, LSan,
UBSan, and Valgrind. Alias mutation, copy isolation at runtime level, transfer lowering,
nil/missing reads, present/missing comma-ok results, delete and nil-delete,
clear and nil-clear, positive and negative size hints, fixed-array key value
equality, key-copy isolation, and definite-leak
behavior are covered. A separate failure test verifies that handwritten Go
panics and generated Nim fails on assignment to a nil map. Map literals,
struct keys/values, and managed pointer values remain rejected.

Read-only `range` is available for supported bounded maps with `:=` declaration
or `=` assignment variables, including key/value, key-only, blank-key, and
no-variable forms. The range expression is evaluated once and a nil map
performs zero iterations. Go and Nim
are compared with an order-independent checksum because neither the mapping nor
the oracle assigns meaning to map traversal order. A range body that writes a
map, calls `delete` or `clear`, or invokes a function that could mutate an alias
is rejected until mutation-during-iteration semantics have their own precise
mapping and differential matrix.

## Scalar C ABI exports

A package function opts into the first C ABI boundary with an `export.name`
entry. The symbol must be a valid, unique C identifier. Parameters and the
optional single result are restricted to built-in `bool`, fixed-width integer,
`float32`, and `float64` values. They cross by value; `bool` is normalized to
`uint8_t` with zero/one conversion in the Nim shim.

An export build produces a shared library, canonical `abi.json`, C header, and
cgo façade. The header is C++ compatible through `extern "C"`; the façade links
the colocated library and exposes the original Go function names. The profile
report records every Go-name-to-C-symbol mapping.

Pointers, slices, strings, structs, defined scalar types, methods, and multiple
results are rejected at their Go declaration spans. In particular, a managed
Nim reference is never exported as a raw C pointer. Those APIs require the
opaque-handle and status/out-result boundary before they can be enabled.

## Exported opaque handles

A named struct can declare its paired release symbol on the type rule:

```json
{
  "types": {
    "Counter": {
      "fields": {},
      "export": { "release": "gtn_counter_release" }
    }
  },
  "functions": {
    "NewCounter": {
      "results": ["owned"],
      "export": { "name": "gtn_new_counter" }
    },
    "Counter.Add": {
      "receiver": "borrow",
      "export": { "name": "gtn_counter_add" }
    }
  }
}
```

An exported `owned` constructor result is registered in a type-specific arena
and returned as a non-zero `uint64_t` token. The token encodes the arena, slot,
and generation; it is not a Nim address. Borrowed receiver methods resolve and
validate it before calling translated code. Constructors and methods use a
`uint8_t` status plus out parameter, so nil outputs and stale handles fail
without inventing a result value. Release clears the strong reference,
increments the generation before slot reuse, and rejects duplicate release.

The generated Go façade returns a pointer to a handle wrapper. Its idempotent
`Close` clears the shared wrapper only after native release succeeds. Generated
method wrappers return `(value, ok)` or `ok`. Pointer parameters, pointer method
results, transferred receivers, and cross-type handles remain rejected.

## Opaque resources

`OpaqueHandle` is an ARC reference around a foreign pointer and a release
callback. Copies retain the one handle object instead of duplicating the raw
resource. `close` clears the pointer only after a successful release, allowing
a failed close to be retried. Destruction invokes release as a final fallback;
it deliberately cannot report an error.

## Current verification boundary

The checked workloads contain an owned `Document -> Section -> Paragraph` path
with weak back-edges and a byte-buffer workload with shared views, explicit
clone, borrow, and transfer policies. Handwritten Go, generated Nim, and the
lower-level Nim ownership workload execute against independent oracles. The
Nim side additionally verifies:

- destruction after the final strong reference, including a temporary resolve;
- stale-ID rejection after destruction and after slot reuse;
- exact document and section destruction counts;
- close failure, retry, aliasing, exact-once release, and destructor fallback;
- AddressSanitizer, standalone LeakSanitizer, UndefinedBehaviorSanitizer, and a
  full Valgrind definite-leak check, including source-generated artifacts.
- scalar C ABI header/manifest signatures, shared-library symbol linkage from
  C, boolean wire conversion, stateful void calls, and cgo façade compilation.
- handwritten Go versus generated Nim opaque-handle workload comparison,
  followed by the same oracle through C; stale calls, duplicate release,
  generation reuse, exact destruction, and Valgrind definite-leak checks.

P1 named-struct pointer lowering, `[]byte` lowering, scalar maps, scalar
value-copy C ABI exports, and generation-checked opaque-handle exports are now
enabled. General status/error mappings, foreign ABI manifests, broader
container operations, and pointer-parameter ABI adapters remain separate P1
work. Moving the backend into OnsenTamago is also a separate integration
change.
