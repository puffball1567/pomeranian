# Tuples as sequences

All positional tuples support `len(tuple)` and the read-only `tuple.length`
property. This includes heterogeneous tuples and the empty tuple `[]`.
Length observes the value without copying or consuming its fields. The
operand is evaluated exactly once even when the length is known statically.

Uniform tuples can be converted to an independently owned fixed array.
Every field must have exactly the same provably copyable type.

```typescript
function result(): int64 {
  const pair: [int64, int64] = [40, 2];
  const values = pair.toArray(); // [2]int64
  const last = values.at(-1);  // {ok: boolean, value: int64}
  let total = 0;
  for (const value of pair) {
    total += value;
  }
  return last.ok && pair.length == 2 ? total : 0;
}
```

`.toArray<T>()` optionally specifies the exact element type. It is required
for an empty tuple, which has no field from which to infer `T`.

```typescript
const empty: [] = [];
const values = empty.toArray<string>(); // [0]string
```

The converted array uses the existing typed array APIs, including checked
`arrayRead`/`.read`, relative `.at`, `.keys`/`.values`/`.entries`, algorithms,
fixed-array writes and conversion back through contextual tuple spread.
Invalid checked positions return `{ok: false, value: <default>}`. They do not
produce an unchecked tuple access. Raw tuple indexing retains its existing
compile-time-position rule.

Direct `for...of` on a nonempty uniform tuple takes one independent fixed-array
snapshot before the loop. Nested owning containers and function values keep
the ordinary recursive copy rules. Source mutations cannot change values in
an existing snapshot. Heterogeneous tuples cannot be converted or directly
iterated as a single-element-type sequence. For an empty tuple, iterate an
explicitly typed `.toArray<T>()` result.

Declared extension methods retain precedence over the builtin `.toArray`.
The builtin takes no value arguments and at most one explicit type argument.
Move-only capabilities and unproved generic copies are excluded from
conversion. Merely observing length does not require a copy proof.

KIR uses `tuple-length` and `tuple-to-array` with canonical positional record
storage. C++ conversion stages the source once, then moves its private fields
into the array. The maximum tuple arity remains 64. Freestanding execution
requires sufficient record/array budgets for the source and converted value;
hosted payloads remain subject to the existing allocation profile.

[Verification results](verification/tuple-sequences.md)

[Tuple value transforms](cpp-tuple-transforms.md) provide precise typed slices,
concatenation, reversal and copy replacement.

[Module tuple constants](cpp-tuple-constants.md) evaluate these operations
before KIR emission and compose with fixed-array extents.
