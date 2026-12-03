# Tuple value transforms

Positional tuples support four copy-producing operations. Every result has a
statically known tuple type, including heterogeneous and empty results.

| Operation | Result |
| --- | --- |
| `tuple.slice()` | Copy of every position |
| `tuple.slice(start, end)` | Positions from inclusive `start` to exclusive `end`; `end` defaults to the tuple length |
| `tuple.concat(first, second)` | Receiver followed by each tuple or fixed-array segment |
| `tuple.toReversed()` | All positions and their types in reverse order |
| `tuple.withElement(position, value)` | Same tuple type with one replaced field |

```typescript
function result(): int64 {
  const packet: [string, int64, boolean] = ["answer", 40, true];
  const tail = packet.slice(1);             // [int64, boolean]
  const changed = tail.withElement(0, 42);  // [int64, boolean]
  const reversed = changed.toReversed();   // [boolean, int64]
  const extra: [] = [];
  const joined = extra.concat(reversed);   // [boolean, int64]
  return joined[0] ? joined[1] : 0;
}
```

Positions accept [pure constant expressions](cpp-tuple-constants.md) reduced
during checking. Runtime bounds are rejected because a heterogeneous tuple's result
type must be known before native execution. Negative positions count from the
end. Slice bounds clamp to `[0, length]`; an end before the start produces an
empty tuple. Negative zero denotes zero. Replacement positions must select an
existing field, and replacement values must match its exact type. Numeric
literal replacements inherit the selected field's type.

`concat` accepts tuples and fixed arrays; dynamic arrays have no fixed arity.
Unannotated homogeneous literals can supply fixed-array segments. Declare a
tuple type for a heterogeneous literal segment. At most 64 segments including
the receiver and at most 64 result fields are accepted. Zero additional
segments produce an independent copy of the receiver.

The receiver is evaluated once before other runtime operands. Concatenation
stages its segments left to right. Replacement evaluates its value after
snapshotting the receiver. A slice that retains no positions still evaluates
its source. All operations require recursively copyable fields, including
strings, owning containers and function values. Copying move-only capabilities
or unproved generic storage is rejected even if a slice would be empty.
Declared extension methods retain their existing precedence.

KIR uses `tuple-slice`, `tuple-reversed` and `tuple-with`; concatenation reuses
`tuple-concat`. Slice/replacement bounds are normalized to checked constant
positions. C++ uses independent source snapshots and moves their private
fields into the result. Existing tuple indexing, spread, length, fixed-array
conversion and freestanding storage budgets continue to apply.

[Verification results](verification/tuple-transforms.md)
