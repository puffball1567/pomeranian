# Combining fixed and owning arrays

`concat` combines fixed arrays and `Array<T>` operands in any order. If at
least one operand is an `Array<T>`, the result is an independently owned
`Array<T>`. All operands must have exactly the same element type.

```ts
function collect(prefix: [2]string, values: Array<string>): Array<string> {
  const suffix: [1]string = ["done"]
  return concat(prefix, values, suffix)
}
```

The [executable example](../examples/mixed-concat.kirsrc) returns 42. Combining
only fixed arrays continues to produce a fixed array with the summed extent.
No explicit conversion or temporary owning input is required for fixed
operands in a mixed operation.

## Ownership and evaluation

Operands are evaluated exactly once, from left to right. The C++ emitter
borrows a stable input when all later operands are read-only. It takes a
snapshot before a later call or unknown effect. The result preserves both
operand and element order and owns its storage independently.

An owning first operand already staged by value can supply the result buffer.
Other private temporaries move their elements into the result. The emitter
checks the combined size before reserving capacity once. These rules also
apply to contextually typed owning array spreads. See
[concat storage verification](verification/concat-storage.md).

Nested arrays remain elements; `concat` does not flatten them. Records may
own nested arrays and other supported copyable values. Copying preserves
string bytes, floating-point payload bits and nullable function values.
This is static value storage rather than JavaScript object identity or shared
backing-array behavior.

```ts
function join<T extends comparable>(left: [2]T, right: Array<T>): Array<T> {
  const empty: [0]T = []
  return concat(empty, left, right, empty)
}
```

Mixed fixed-to-owning conversion requires a recursive generic copy-value proof. Unbounded generic
parameters, resources and capabilities cannot be hidden in empty operands.
The existing owning-only root-parameter substitution policy is retained.
The frontend and KIR validator independently enforce operand shapes, element
agreement and copy bounds. Existing `dynamic-concat` transport and native
array iterators handle mixed storage; no new trusted opcode is introduced.

Contextually typed owning literals also accept fixed spreads, including an
all-fixed spread whose explicit result annotation requests owning storage:

```ts
function copy(values: [2]string): Array<string> {
  return [...values]
}
```

## Limits

- Between 2 and 64 array operands are accepted. Fixed operands retain their
  existing shape and storage limits.
- Mixed results require the hosted allocation profile. This does not add
  heap allocation to the freestanding profile.
- Elements are not implicitly converted. Arbitrary iterables, tuples and
  heterogeneous arrays are not array operands.
- An untyped leading empty literal still requires an element context. Use an
  explicit `[0]T` binding, an `Array<T>` result annotation, or place the literal
  after an operand that supplies a usable element context.
- Builtin explicit type arguments are rejected. Use an ordinary generic
  wrapper when needed; user-declared functions keep normal lookup precedence.

The [verification report](koichiro-compiler-verification.md) records executed
handwritten-Go comparisons, evaluation-order checks and compiler/runtime
memory checks. The [selected correspondence inventory](cpp-pomeranian-correspondence.md)
continues to distinguish partial functionality from closed acceptance goals.
