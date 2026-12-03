# Temporary owners in lazy value expressions

Conditional values and boolean short circuit accept supported temporary owners
through checked calls. A `Box<T>` constructor, factory or owner-valued selection
can also be observed directly with `boxRead`.

```ts
function read(owner: Box<int64>): int64 {
  return boxRead(owner)
}

function result(): int64 {
  const value = boxRead(box(1)) > 0 ? read(box(40)) : read(box(0))
  return value + 2
}
```

The [example](../examples/lazy-owner-temporaries.kirsrc) returns 42. The guard
runs once; only the chosen branch allocates and invokes its reader. Automatic
destruction releases temporary owners. No user release, move or lifetime
annotation is required.

## Supported arguments

- All nine Box payload families: boolean and signed/unsigned 8/16/32/64-bit integers.
- Box constructors, direct owner-returning factories and nested whole-owner selections.
- BoundedBox constructors/factories/selections passed to checked direct functions.
- Supported owning structural records passed whole to read-borrowing or consuming
  functions, including fresh literals and record-returning factories.

Existing [conditional owner transfer](cpp-owner-selection.md) rules apply inside
an argument. For example, `flag ? read(other ? a : b) : 0` may transfer either
`a` or `b` into a temporary, even though `read` only borrows that temporary.
Both sources are unavailable afterwards until reinitialization. Passing an
existing whole variable directly to a read-borrowing function does not move it.
Consuming calls retain their ordinary transfer and cleanup contracts.

Type checks, parameter modes, path-specific moved states, lexical reference
lifetimes and alias checks remain mandatory. A borrowed input cannot become an
independent owner. Partial field extraction, native-owner arguments through this
extension, generic owner specialization and conditional reference results remain
unsupported. Mutable parameters and checked-pool writes still require stable
variable receivers: `mutate(box(1))` and `boxWriteChecked(tryBox(1), 2)` remain
errors. [Direct checked-pool observations](cpp-bounded-observations.md) now also
accept constructors, factories and selected whole owners without a read wrapper.
[Read-only owning-record fields](cpp-owner-projections.md) additionally supply
borrowed Box arguments and copyable metadata in these lazy value expressions.

## Temporary scopes and bounded pools

Temporaries retain C++ full-expression lifetime. A temporary bound to a const
reference parameter normally survives until the containing full expression ends,
rather than being destroyed the moment that callee returns. Unselected operands
are never created. A consuming callee can release its transferred parameter at
callee exit under its normal contract.

```ts
function has(owner: BoundedBox<int64>): boolean {
  return boxHas(owner)
}

// With one pool slot, the second allocation fails normally: the first
// borrowed temporary still occupies that slot through this full expression.
const both = has(tryBox(1)) && has(tryBox(2))

// Both temporary handles above have now been destroyed; the slot is reusable.
const next = tryBox(42)
```

Box-bearing `?:` uses a structured `if/else` expression body. The guard's full
expression ends before its chosen branch starts; a temporary created only for
that guard is therefore released before a branch allocation. Boolean chains
retain native `&&`/`||` lifetime and short-circuit behavior. This distinction is
tested at pool capacities zero, one and two. Pool unavailability is an ordinary
checked result, with no deliberate crash or allocation-limit failure test.

The [argument admission](../kir/lazy_owner_arguments.go) and existing
[branch ownership walk](../kir/lazy_ownership.go) compose with checked call
emission. No new runtime allocation, join flag or reference-count mechanism is
introduced by the lazy expression itself. Selected factories and ordinary
Box/record/string values retain their own storage costs. Strict freestanding
storage restrictions remain unchanged.

## Verification

[Source-to-native tests](../internal/cppfrontendtest/lazy_owner_temporaries_test.go)
compare complete results and ordered factory traces against handwritten Go.
They cover nine scalar owner families, temporary and whole-record borrowing,
consumption, nested owner selections and bounded lifetime/reuse. Negative graphs
retain moved/observed input, alias, partial-field and mutable-temporary errors.
[KIR checks](../kir/lazy_owner_arguments_test.go) exercise transport, nested
transfer joins and admission boundaries. Executed modes and exclusions are
recorded in [the verification report](verification/lazy-owner-temporaries.md).
