# Inference after an explicit type prefix

A generic function can keep its leading explicit type arguments while inferring
remaining required parameters from checked values:

```ts
function keep<P, V>(marker: P, value: V): V { return value }

function result(): int64 {
  const text = keep<int8>(7, "answer")
  const selected: (marker: int8, value: int64) => int64 = keep<int8>
  if (text != "answer") { return -1 }
  return selected(7, 42)
}
```

The [runnable example](../examples/partial-type-inference.kirsrc) returns 42.
The explicit `P = int8` stays fixed. The direct call infers `V = string`, and
the complete function annotation selects `V = int64` for the saved reference.

## Selection order and compatibility

A nonempty explicit prefix first uses the established default-type selection
rules. If that fully determines the declaration's type arguments, those types
remain fixed before checking operands. For example, a declaration with
`P, V = uint8` still selects `V = uint8` after `<int8>`; a supplied literal 256
is rejected rather than changing that choice to int64. Annotating that fully
selected reference with an incompatible int64 signature also remains an error.

If required slots remain unresolved, the explicit prefix is retained and
ordinary deduction supplies the remaining types. Deduced evidence precedes
fallback defaults, including dependent defaults. For example:

```ts
function select<P, V, W = string>(marker: P, value: V, result: W): W {
  return result
}

function check(): boolean {
  return select<int8>(7, int64(1), true) // V = int64; W = boolean
}
```

Without an explicit list, existing inference-before-default behavior is
unchanged. Earlier checked operands can supply the context for later array
literals and callbacks; later operands do not retroactively type earlier ones.
A direct call's expected return type is not deduction evidence. Missing,
conflicting or constraint-violating evidence remains an error.

## Functions, methods and references

Named functions, module arrows, static/instance methods and ordinary rest calls
use the shared selection path. Rest element evidence can come from values or
typed fixed/dynamic spreads. Explicit parameters retain their ordinary literal
range checks and exact type requirements.

A complete function-value annotation can infer the remaining parameters from
its argument and result types. Bound methods can also use the saved receiver
as evidence. The resolved receiver must still exactly match. References retain
ordinary recursive copyability, constraint, lifetime and complete-signature
checks. A bare unresolved partial reference does not become a polymorphic
runtime value; known concrete aliases retain their already selected signature.

Empty literals still require context. Unused required parameters cannot be
inferred, even if the function otherwise returns a known type. Generic overload
groups, new generic lists on local arrows, general escaping capture/resource
signatures and public native template interfaces remain outside this profile.

## Representation and ownership

Selection finishes in the frontend. KIR receives complete ordinary type
arguments; there is no placeholder type, runtime dictionary, new opcode or
schema field. Private C++ templates and existing fixed-signature adapters
execute the selected operations. Arrays, records, strings and receiver snapshots
retain their existing value copies and automatic cleanup. There is no new
allocation mode, reference counter or user memory-management operation.
Freestanding and native public signature restrictions remain unchanged.

See the [verification report](verification/partial-types.md) for independent
Go comparisons, default-policy regressions and compiler/runtime memory checks.

Named generic callbacks in array algorithms can also infer from collection operands; see [array callback inference](cpp-array-callback-inference.md).
