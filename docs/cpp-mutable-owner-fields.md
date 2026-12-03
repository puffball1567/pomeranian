# Mutable Box fields in owning records

A mutable record binding can update its direct scalar Box fields without
extracting, moving or replacing the owners:

```ts
type Counter = { value: Box<int64>, tag: int64 }

function add(counter: Counter, amount: int64): void {
  boxWrite(counter.value, boxRead(counter.value) + amount)
}

function result(): int64 {
  let counter: Counter = { value: box(40), tag: 7 }
  add(counter, 2)
  return boxRead(counter.value) // 42; counter still owns its Box
}
```

The compiler infers a call-scoped mutable borrow for `counter`. Generated C++
passes the existing record by reference; a Box-taking update function receives
a reference to its existing field. No new Box, reference count, owner copy or
manual release is introduced by the borrow. Direct `boxWrite(counter.value, n)`
and forwarded/recursive update functions follow the same rule. A function that
later transfers its record consumes it; consumption takes precedence over
mutation in the fixed-point inference.

## Stable roots and exclusive access

A mutable field must be a direct scalar Box field of an existing supported flat
owning-record variable. A `let` record can be updated; a `const` record cannot,
including through helpers. An explicitly read-borrowed KIR record parameter
cannot be updated. Temporary factories and whole-record selections can still
be read, but cannot supply a mutable field borrow. Bind a fresh result to `let`
first. Mutation after any possible whole-record transfer remains rejected.

The whole containing record is the exclusive borrow unit. Two distinct records
may be updated together. Two fields from the same record may not be supplied
together when either argument mutably borrows, even if they are distinct
fields. This conservative rule does not require field-sensitive lifetime
tracking or let a reference escape.

```ts
let first = makeCounter()
let second = makeCounter()
updatePair(first.value, second.value) // Independent record roots.
updatePair(first.value, first.other) // Rejected: overlapping record borrow.
```

The `boxWrite` RHS completes before payload replacement. It may read the same
record's payloads or metadata, including through read-only helpers:

```ts
boxWrite(counter.value, boxRead(counter.value) + counter.tag)
```

A nested RHS call that mutates or consumes the same record is rejected. Other
call arguments and ordinary sibling operands retain exclusive-access checks;
compute dependent scalar arguments in a preceding statement. Independent
stateful sibling values now compose through [ordered field arguments](cpp-field-arguments.md). Lazy `?:`, `&&`
and `||` retain their structured evaluation boundaries, so the selected update
runs once and its borrow ends before the next stage.

## Composition and limits

The nine supported scalar Box payload families are boolean and signed/unsigned
8/16/32/64-bit integers. Mutated records can subsequently be moved, returned or
spread as whole values. A helper can borrow a field while constructing a fresh
independent Box. Callback-local mutable records work without capturing an outer
owner. Private owners may be used by public C++/scalar C ABI wrappers whose
public signatures remain supported value types.

This updates scalar payloads, not the owners themselves.
[Copyable metadata writes](cpp-owned-record-metadata.md) also preserve owners.
[Whole Box field replacement](cpp-owner-field-replacement.md) installs a new
owner separately from payload mutation. Partial owner extraction, nested owning records,
owner containers, public owner ABI types and escaping mutable references retain
their existing restrictions. The hosted scalar Box allocator remains hosted;
this feature does not bypass the strict freestanding profile or provide total
memory/WCET guarantees. Bounded checked observations can supply copyable RHS
values, with their existing guard lifetimes and zero-capacity behavior.

The [root admission](../kir/owner_mutable_projections.go) checks a real typed
field anchored in a whole variable. Mutation inference and ownership effects
use that root, while ordinary flow validation enforces const, borrowed and
moved states. See [verification](verification/mutable-owner-fields.md) for the
executed corpus, dynamic tools, exclusions and progress accounting.
