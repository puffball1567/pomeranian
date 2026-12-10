# Rest construction and extension methods

Explicit source constructors and nongeneric extension methods accept a final
homogeneous rest parameter. They use ordinary owning arrays and automatic
cleanup, including strings. Empty packs and mixed array spreads are supported.

```ts
class Total {
  value: int64
  constructor(head: int64 = 30, ...values: Array<int64>) {
    this.value = head
    for (const value of values) { this.value += value }
  }
}

function plus(this: int64, ...values: Array<int64>): int64 {
  let sum = this
  for (const value of values) { sum += value }
  return sum
}

function result(): int64 {
  const values: Array<int64> = [5, 7]
  const total = new Total(30, ...values)
  return total.value.plus()
}
```

The [runnable example](../examples/rest-construction.kirsrc) returns 42.
Existing [source rest methods](cpp-rest-methods.md) and
[rest overload rules](cpp-rest-overloads.md) apply to this extension too.

## Construction and evaluation

Supply every fixed parameter before the first rest segment. Omit a trailing
fixed suffix only when each omitted parameter has a default; that form also
supplies an empty rest array. Defaults may read earlier parameters. The rest
parameter cannot have a default.

Constructor operands run once from left to right. Omitted fixed defaults then
run in declaration order, followed by field initializers and the selected
constructor body. Constructor bodies retain complete-field initialization
checks, branch-local initialization groups, permitted early completion and
ordinary updates after initialization. Rest arrays can be captured by the
existing private initialization helpers without exposing a partial object.

Constructor aliases and ordinary fixed `public`/`readonly` parameter properties
compose with a trailing rest parameter. Rest parameter properties themselves
are rejected. Constructor overloading uses exact types, arity and spread
positions, without a fixed-over-rest preference. A fixed `Array<T>` parameter
and rest `Array<T>` parameter are distinct declarations.

An extension receiver is evaluated once before supplied arguments. Defaults
may read the receiver. Dot and literal-key calls, owning value receivers,
capturing-arrow direct calls and mixed fixed/rest groups use the existing
value-method implementation. A local binding with the method's name retains
the ordinary extension-name shadowing rule. Complete function annotations can
select fixed candidates from a mixed group.

## Boundaries

This adds no C/C++ ellipsis or new KIR opcode. Packing uses ordinary owned
arrays and can allocate; it is not bounded or freestanding storage. The
64-rest-segment limit still applies, with a spread array counting as one
segment. Existing declaration, value-copy and initialization limits remain.

Generic constructors/classes, constructor
delegation, general continuing-path first initialization, first-class rest
method references are separate work. Native
variadic imports/exports and arrow/getter rest declarations remain rejected.

Complete handwritten-Go comparisons and static/native memory checks are
recorded in [compiler verification](koichiro-compiler-verification.md).

[Generic extension methods](cpp-generic-extensions.md) also support direct rest
calls with receiver-based type inference.

[Direct optional source calls](cpp-optional-source-calls.md) also support method
and known rest invocations while preserving void optional-call semantics.

[Saved rest methods](cpp-saved-rest-methods.md) support inferred const bindings,
immutable aliases and local ordinary/optional calls without exposing general
rest function pointers.
