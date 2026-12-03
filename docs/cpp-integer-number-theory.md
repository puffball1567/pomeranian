# Integer midpoint, GCD and LCM

Three builtins accept two exactly matching integer operands, including
integer-constrained generic values. Each input runs once in source order.

| Operation | Result | Contract |
| --- | --- | --- |
| `midpoint(a, b)` | `T` | Nonoverflowing mathematical midpoint, with odd differences rounded toward the first endpoint. |
| `tryGcd(a, b)` | `{ok: boolean, value: T}` | Nonnegative greatest common divisor if representable in `T`; zero on failure. |
| `tryLcm(a, b)` | `{ok: boolean, value: T}` | Nonnegative least common multiple if representable in `T`; zero on failure. |

```ts
function result(): int64 {
  assert(midpoint(0, 3) == 1)
  assert(midpoint(3, 0) == 2)
  const divisor = tryGcd(84, -42)
  const period = tryLcm(6, 7)
  assert(divisor.ok && divisor.value == 42)
  assert(period.ok)
  return period.value
}
```

The [runnable example](../examples/integer-number-theory.kirsrc) also checks
signed minima, unsigned maxima and zero operands.

## Midpoint and representable magnitudes

The midpoint is computed without overflowing the sum or difference of the
endpoints. Swapping endpoints can change an integer result by one: the rounding
bias follows the first endpoint. For int64 minimum and maximum, the result is
`-1` in that order and `0` in the reverse order. Equal endpoints return that
endpoint, including the signed minimum or unsigned maximum.

GCD and LCM use the magnitudes of their inputs. `tryGcd(0, 0)` succeeds with
zero; LCM with either input zero also succeeds with zero. Negative inputs do
not produce a negative GCD or LCM.

Signed-minimum input is not itself a rejection. Its magnitude is handled in an
unsigned representation, so `tryGcd(int8(-128), int8(1))` succeeds with one.
`tryGcd(int8(-128), int8(0))` fails because positive 128 is not representable
in int8. `tryLcm(int8(-128), int8(0))` succeeds with zero; replacing the second
operand by one fails. Every failure returns `{ok: false, value: T(0)}`.

LCM checks a reduced product against the result type's maximum before
multiplying. It never evaluates an overflowing signed absolute value or product,
and zero inputs never reach an integer division by zero.

## Types, lookup and composition

Concrete support covers int8/int16/int32/int64 and uint8/uint16/uint32/uint64,
including aliases. Generic values require `integer`, `signedInteger` or
`unsignedInteger` constraints. Broader `number` and `comparable` constraints do
not prove this domain. Floating/pointer midpoint and arbitrary mathematical
integer source types are not exposed by these APIs.

```ts
function period<T extends integer>(a: T, b: T): {ok: boolean, value: T} {
  return tryLcm(a, b)
}
```

These are direct builtins. Ordinary source functions with the same names keep
lookup priority; private functions in another module do not intercept the
caller's builtin. Saved builtin references and explicit builtin type arguments
are rejected. Source wrappers can provide ordinary typed function values.

Module constants and fixed array bounds can use these operations when their
operands are compile-time values. For example, `[tryLcm(3, 4).value]uint8`
has twelve elements. An unrepresentable GCD or LCM folds to the usual
`{ok: false, value: 0}` result. [Compile-time verification](verification/integer-operation-constants.md)

Results use automatic scalar/record value storage and cleanup, composing with
supported arrays, callbacks, branches and nominal value fields. Source public
C++ and selected C ABI exports retain their existing signature restrictions.

## Allocation, work and implementation

C++20 `std::midpoint` supplies integer midpoint. GCD/LCM use unsigned magnitudes
and Euclidean remainder steps; signed input is never negated in its signed
type. Checked result records are initialized before any early return. No heap
allocation, dynamic error object or reference counting is added.

The freestanding source profile accepts the operations and retains its explicit
record-field budget for checked results. Midpoint is scalar. Euclidean helper
work depends on the operands; source loop-entry caps do not instrument this
native helper. A separately audited core establishes the tested object's memory
and symbol properties, not general WCET or cross-target execution guarantees.

Three KIR operations independently validate arity, exact result shapes,
metadata and function-aware integer constraints. Native operands are explicitly
typed and staged separately before the helper call. Helpers are emitted only
for modules containing these operations.

Reference tests use handwritten Go `math/big` operations for exact mathematical
results and range decisions. They cover all 65,536 input pairs for both 8-bit
signednesses, wider boundary/seeded pairs, consecutive Fibonacci numbers, direct
and generic variants, full flags/values, ordered effects, separate library/C ABI
clients and a nonallocating core. Executed modes and environment-specific skips
are recorded in [the feature verification report](verification/integer-number-theory.md).
