# Tuple spread and rest

A declared or contextual tuple type fixes the arity and element types of a
spread literal. Tuple and fixed-array inputs can be combined with ordinary
values. Each input is evaluated once, from left to right. Values are copied
into independent snapshots before later inputs are evaluated.

```typescript
type Pair = [string, int64];
function extend(pair: Pair): [string, int64, boolean] {
  return [...pair, true];
}
function result(): int64 {
  const full: [string, int64, boolean] = [...["answer", 42], true];
  const [label, ...tail] = full;
  const [answer, valid, ...empty] = tail;
  const rebuilt: [int64,] = [...empty, answer];
  return valid ? rebuilt[0] : 0;
}
```

A rest binding receives a new tuple with positions numbered from zero.
It can follow omitted positions and can retain the whole tuple. Rest
assignment accepts an existing target with exactly the retained tuple type.
Direct Map pair iteration uses the same destructuring rules. [Constant-index tuple writes](cpp-tuple-writes.md) support element
assignment and compound updates as well as whole-tuple assignment.

`[]` is an empty tuple annotation and can be named by an alias. It shares
the zero-field structural record representation. An empty spread contributes
no fields but still evaluates its operand. `[T,]` denotes a singleton tuple;
fixed arrays keep the separate `T[N]` notation.

The result is bounded to 64 positions. Dynamic arrays cannot be spread into
a tuple because their runtime length is not a compile-time arity. A spread
requires a contextual tuple type; unannotated array literals retain their
existing homogeneous-array inference. Spread and rest copies require
provably copyable values, including recursively owned containers and
constrained generic values. Move-only resources and unproved generic
parameters are rejected. These operations do not relax native FFI contracts.

KIR represents concatenation with `tuple-concat` and canonical positional
record types. The C++ emitter retains private whole-segment snapshots and
moves each field into its result. Rest extraction uses the ordinary
snapshot and checked record projections. Freestanding scalar tuples require
sufficient record-field and fixed-array budgets; hosted payloads retain
their allocation restrictions.

[Verification results](verification/tuple-spread.md)

[Tuple sequence operations](cpp-tuple-sequences.md) provide length,
uniform fixed-array conversion and direct snapshot iteration.

[Tuple value transforms](cpp-tuple-transforms.md) provide precise typed slices,
concatenation, reversal and copy replacement.
