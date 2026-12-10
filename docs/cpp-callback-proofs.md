# Immutable non-null callback values

Collection algorithms accept a saved `const` callback when its checked
initializer proves that it cannot be null. Ordinary aliases, generic function
references, capture-free arrows, non-null conditional branches and coalescing
with a non-null fallback retain this evidence.

```ts
function result(): int64 {
  const readings: Array<int64> = [20, -1, 22]
  const positive = (value: int64): boolean => value > 0
  const predicate = positive
  const add = (sum: int64, value: int64): int64 => sum + value
  return reduce(filter(readings, predicate), add, 0)
}
```

The [executable example](../examples/callback-proofs.kirsrc) returns 42. The
existing callback signatures and index rules are unchanged. Mapping, filtering,
flattened mapping, folds, searches, predicates, sorting and void visitation
share this handling for their supported fixed/owning inputs.

## Preserve the saved value

The compiler keeps the actual initialized function pointer. It does not replay
the initializer or replace a conditional selection with a convenient reference.
For example, if `selected` holds `second`, it continues to invoke `second`:

```ts
function first(value: int64): int64 { return value + 1 }
function second(value: int64): int64 { return value + 2 }
function transform(values: Array<int64>, flag: boolean): Array<int64> {
  const selected = flag ? first : second
  const alias = selected
  return map(values, alias)
}
```

An effectful initializer such as `makeCallback() ?? first` is evaluated once at
declaration. Reusing its immutable result does not call `makeCallback` again.
Ordinary pointer storage, returns and original/copied pointer identity retain
their existing value behavior.

## Captures and backend validation

Evidence follows initialized immutable value captures, including flattened
nested callable environments and their default adapters. Captures remain
independent value snapshots with the same lexical generic arguments. This adds
no mutable/shared or escaping environment support.

The frontend uses existing KIR function coalescing to expose an independent
non-null proof to the backend. Its left operand is the actual saved value;
its fallback is a pure checked function reference with the same signature.
For a valid immutable value the saved pointer is already non-null, so the proof
reference is not selected. The backend validates the ordinary coalescing and
reference types/bounds; it does not trust a new non-null assertion opcode.

The callback expression is still evaluated once, after the input snapshot and
before iteration. A guard, when retained by C++ optimization, is outside the
element loop. There is no closure heap object, runtime type dictionary, new KIR
opcode or user lifetime operation. Existing snapshot/element copies can allocate;
no speedup or total-allocation bound is promised.

## Remaining constraints

Mutable function bindings, unknown callback parameters/returns, nullable-only
initializers and untracked array/record projections do not gain a proof. They
still need an explicit non-null fallback at the call site. Null remains invalid
for these owning algorithms even when the input is empty. A `const` copy of an
unknown mutable value is still unknown.

Wrong signatures, non-boolean predicates, void mapping results, incompatible
index types, temporal-dead-zone reads, unproved generic arguments and forbidden
owner/reference captures remain normal compile-time errors. This evidence
does not prove termination or arbitrary callback-body safety. Default argument
provenance remains a separate [immutable-alias contract](cpp-default-aliases.md);
proving non-nullness does not add defaults to arbitrary runtime function values.

## Verification

`TestCPPFrontendCallbackProofs` compares 512 input pairs across twelve scalar,
boolean, floating and string families with handwritten Go. Each case observes
eleven complete arrays, six scalar values and five metrics, including generic
aliases, selected/coalesced pointers, nested captures and collection algorithms.
Floating copy observations retain exact NaN payload/sign and signed-zero bits;
strings retain every byte. A separate native assertion compares an original
pointer with its saved alias; it does not assume identity between independently
created generic references or compare Go function addresses.

Repeated effects check initializer-once behavior, selected pointers that differ
from proof references, supplied/defaulted callbacks and void visits. Accepted
and normally rejected compiler cases cover copy bounds, nullability, mutation,
signature/type mismatches, TDZ and nested owning-record results. Actual modes,
memory checks and regression results are recorded in
[compiler verification](koichiro-compiler-verification.md).
