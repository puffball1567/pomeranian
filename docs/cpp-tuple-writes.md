# Tuple element writes

Mutable tuples accept assignments at a statically known position. The
selected position determines the exact value type. Selectors use the shared [pure constant-expression proof](cpp-tuple-constants.md)
and reduce to a literal during checking, as tuple reads do. The same operation works
inside fixed arrays, records, source class fields and constrained generic
value functions.

```typescript
function swap<T extends comparable>(a: T, b: T): [T, T] {
  let pair: [T, T] = [a, b];
  [pair[0], pair[1]] = [pair[1], pair[0]];
  return pair;
}
function result(): int64 {
  let row: [int64, boolean] = [40, false];
  row[0] += 2;
  row[1] ||= true;
  return row[1] ? row[0] : 0;
}
```

Numeric, bitwise, shift and string compound updates use the existing checked
value-update rules. Integer increment/decrement use the same defined wrapping
arithmetic as other native integer operations. Floating and complex updates
retain their element widths. Boolean `&&=`/`||=` and callback `??=` evaluate
the right-hand side only when required. Prefix/postfix increment and decrement
are statement operations; their result is not a value expression.

Selectors are evaluated once, left to right, before the right-hand side of
an ordinary write. Pattern assignment first snapshots its entire source,
then visits targets in source order. Tuple positions become structural record
fields before KIR validation. Runtime fixed-array selectors in mixed paths
keep their checked bounds and staging behavior.

Tuples and their owning payloads retain value-copy semantics. Writing into a
mutable copy does not mutate an earlier snapshot. Owned arrays, Maps and
callback fields keep the existing automatic memory policy. Native resources
remain subject to the ordinary ownership and FFI contracts.

Const or uninitialized roots cannot be updated. Class receiver and readonly
field restrictions remain enforced for nested tuple writes. Nonconstant tuple positions,
negative/out-of-range positions, wrong element types, invalid operators and
writes into empty tuples are compile-time errors. The tuple width remains
bounded to 64, and existing path-depth/storage budgets still apply. Fixed
arrays preserve their existing `T[N]` syntax and pure-array lowering.

Freestanding integer/boolean tuples require explicit array and record-field
budgets for all stored aggregates. Hosted payloads do not become available
in the freestanding profile through an element write.

[Verification results](verification/tuple-writes.md)

[Tuple sequence operations](cpp-tuple-sequences.md) provide length,
uniform fixed-array conversion and direct snapshot iteration.

[Tuple value transforms](cpp-tuple-transforms.md) provide precise typed slices,
concatenation, reversal and copy replacement.
