# Checked division and unary integer operations

Six builtins operate on exact-width integers, including integer-constrained
generic values. Each operand is evaluated once in source order. No heap
allocation or runtime method table is added.

| Operation | Result | Failure or saturation |
| --- | --- | --- |
| `tryDiv(a, b)` | `{ok: boolean, value: T}` | Fails for zero divisors or an unrepresentable quotient. |
| `tryRem(a, b)` | `{ok: boolean, value: T}` | Fails for zero divisors. Signed minimum modulo `-1` succeeds with zero. |
| `tryNeg(a)` | `{ok: boolean, value: T}` | Fails when mathematical negation is outside `T`. |
| `tryAbs(a)` | `{ok: boolean, value: T}` | Fails when the nonnegative magnitude is outside `T`. |
| `saturatingNeg(a)` | `T` | Clamps mathematical negation to the nearest bound of `T`. |
| `saturatingAbs(a)` | `T` | Clamps mathematical magnitude to the maximum of `T`. |

Every failed `try*` operation returns zero, not a truncated value. Successful
division truncates toward zero; remainder has the dividend's sign or is zero.
No overflowing signed negation, zero-divisor division/remainder, or signed
minimum divided by `-1` is evaluated by the generated C++.

```ts
function divide<T extends integer>(a: T, b: T): {ok: boolean, value: T} {
  return tryDiv(a, b)
}

function result(): int64 {
  const answer = divide(int64(84), int64(2))
  const invalid = tryDiv(1, 0)
  assert(answer.ok && !invalid.ok && invalid.value == 0)
  return answer.value
}
```

See the [runnable boundary example](../examples/integer-safe.kirsrc).

## Signed and unsigned bounds

The supported concrete types are `int8`, `int16`, `int32`, `int64`, `uint8`,
`uint16`, `uint32` and `uint64`, including transparent aliases. Binary operands
must have the same type. The second operand's literals use the first operand's
type context. Generic operands require `integer`, `signedInteger` or
`unsignedInteger`; broader `number` or `comparable` constraints are insufficient.

For signed `T`, negating or taking the magnitude of its minimum value fails.
Both saturating unary operations return the maximum value for that input.
For unsigned `T`, `tryNeg(0)` succeeds; negating a positive value fails.
Unsigned `saturatingNeg` returns zero, while `tryAbs` and `saturatingAbs` preserve
the input. For example:

| Expression | Result |
| --- | --- |
| `tryDiv(int8(-128), int8(-1))` | `{ok: false, value: int8(0)}` |
| `tryRem(int8(-128), int8(-1))` | `{ok: true, value: int8(0)}` |
| `tryDiv(int8(-7), int8(2))` | `{ok: true, value: int8(-3)}` |
| `tryRem(int8(-7), int8(2))` | `{ok: true, value: int8(-1)}` |
| `saturatingAbs(int8(-128))` | `int8(127)` |
| `tryNeg(uint8(1))` | `{ok: false, value: uint8(0)}` |

The earlier `checkedAdd`, `checkedSub` and `checkedMul` APIs retain their
`{overflow, value}` contract, including truncated results on overflow. The new
`try*` operations use success flags and zero on failure. They do not change
ordinary arithmetic operators or the earlier saturating add/subtract/multiply
operations. Floating values and arbitrary mathematical integers are not added.

## Lookup, storage and freestanding use

These are direct builtins. Normal source functions with the same spelling
retain name lookup priority; private functions in another module do not
intercept the caller's builtin. Saving a builtin name as a function value and
explicit builtin type arguments are rejected. A source wrapper can provide
an ordinary typed callable or generic function.

Pure calls also work in module constants and fixed array bounds.
For example, `type Row = [tryDiv(42, 6).value]int64` defines a seven-element
array. Checked flags and values follow the same width and failure rules.
[Compile-time verification](verification/integer-operation-constants.md)

Results are ordinary scalar/record values with automatic copies and cleanup.
They compose with supported containers, callbacks, branches and nominal value
fields. The nonallocating freestanding profile supports these operations with
its explicit record-field budget where checked result records are used. No
dynamic error object or allocator is required. This does not establish an
instruction-time bound or cross-target execution guarantee.

## Implementation and evidence

Six KIR operations independently validate arity, exact operand/result shapes,
metadata and function-aware integer constraints. C++ stages operands separately
before calling a typed helper. Signedness-dependent checks use compile-time
branches, and invalid divisions or negations return before the machine operation.
Helpers are emitted only for modules containing these operations.

Native comparisons use handwritten Go `math/big` calculations of mathematical
results and representable ranges, independently of the C++ guards. They cover
all 65,536 8-bit operand patterns for both signednesses, wider boundary/seeded
pairs, direct and generic functions, full flags/values, native effect order and
a separately audited freestanding core. Compiler-self checks cover accepted
and rejected modules. Executed modes, results and skips are recorded in
[compiler verification](koichiro-compiler-verification.md).
