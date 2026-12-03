# Checked bit ceiling and integer alignment

Four builtins operate on unsigned integer sizes and offsets. The operations
allocate no dynamic storage and are available in the nonallocating source profile.

| Operation | Result | Contract |
| --- | --- | --- |
| `tryBitCeil(value)` | `{ok: boolean, value: T}` | Smallest representable power of two greater than or equal to the input; zero maps to one. |
| `tryAlignUp(value, alignment)` | `{ok: boolean, value: T}` | Smallest representable aligned multiple greater than or equal to the input. |
| `tryAlignDown(value, alignment)` | `{ok: boolean, value: T}` | Largest aligned multiple less than or equal to the input. |
| `isAligned(value, alignment)` | `boolean` | Whether the input is an exact multiple of a valid alignment. |

An alignment must be a nonzero power of two. Every failed checked operation
returns `{ok: false, value: T(0)}`. Invalid alignments make `isAligned` return
false, including when the value is zero. A valid alignment of one preserves
every value and makes the predicate true.

```ts
function result(): int64 {
  const size: uint64 = 37
  const up = tryAlignUp(size, 16)
  const down = tryAlignDown(size, 16)
  assert(up.ok && up.value == uint64(48))
  assert(down.ok && down.value == uint64(32))
  assert(tryBitCeil(size).value == uint64(64))
  assert(!isAligned(size, uint64(16)))
  assert(isAligned(up.value, uint64(16)))
  return int64(tryAlignUp(uint64(41), uint64(2)).value)
}
```

See the [runnable example](../examples/integer-alignment.kirsrc).

## Bounds and types

Concrete support covers uint8, uint16, uint32 and uint64, including transparent
aliases. A binary operation requires matching operand types. Literals in the
alignment position receive the first operand's type context. Generic values
require `unsignedInteger`; `integer`, `signedInteger`, `number` and `comparable`
alone are insufficient. Signed, floating, boolean and pointer inputs are rejected.

```ts
function rounded<T extends unsignedInteger>(size: T, alignment: T): {ok: boolean, value: T} {
  return tryAlignUp(size, alignment)
}
```

For a type with `N` value bits, `tryBitCeil` accepts inputs through `2^(N-1)`.
Larger inputs fail before evaluating an unrepresentable bit ceiling. This is
the checked entry point for sizes not already known to fit; scalar `bitCeil`
retains its existing representability precondition and return type.

Upward rounding checks the representable limit before adding the alignment
mask. Downward rounding cannot exceed the input when the alignment is valid.
No overflow is used as a sentinel. For example:

| Expression | Result |
| --- | --- |
| `tryBitCeil(uint8(0))` | `{ok: true, value: uint8(1)}` |
| `tryBitCeil(uint8(128))` | `{ok: true, value: uint8(128)}` |
| `tryBitCeil(uint8(129))` | `{ok: false, value: uint8(0)}` |
| `tryAlignUp(uint8(255), uint8(2))` | `{ok: false, value: uint8(0)}` |
| `tryAlignDown(uint8(255), uint8(2))` | `{ok: true, value: uint8(254)}` |
| `tryAlignDown(uint8(0), uint8(3))` | `{ok: false, value: uint8(0)}` |

These four operations fold on unsigned fixed-width constants, including
in array lengths and repeat counts. For example,
`type Buffer = [tryAlignUp(uint16(41), uint16(16)).value]uint8` defines a
48-element array. [Compile-time verification](verification/integer-layout-constants.md)

## Evaluation and storage

Inputs run once in source order and are staged with their exact KIR types.
Normal source functions with the same names keep lookup priority; a private
function in another module does not intercept the caller's builtin. Saving a
builtin name as a function value and explicit builtin type arguments are
rejected. A source wrapper can expose an ordinary typed callback.

Checked results use automatically managed scalar/record values and compose
with supported containers, callbacks, branches and nominal value fields.
The freestanding profile retains its explicit two-field budget for checked
records; the boolean predicate requires no result record. Selected public C++
and C ABI wrappers retain their existing signature restrictions.

These operations align integer offsets; they do not allocate or relocate
objects, dereference pointers, validate provenance, guarantee device access
alignment or establish a total heap/stack/WCET bound. Those remain separate
storage, pointer and target contracts.

## Implementation and evidence

Four KIR operations independently validate arity, exact operand/result shapes,
metadata and function-aware unsigned constraints. C++ validates alignments and
arithmetic bounds before applying masks or invoking a bit ceiling. Helpers are
emitted only for modules containing these operations. No deliberate trap or
manual memory operation is introduced by these checked APIs.

Reference tests use handwritten Go `math/big` powers, division and remainder
to determine rounded multiples independently of the native masking algorithm.
They cover all uint8 value/alignment pairs, all uint16 values with cycling
power-of-two alignments, wider boundary/seeded cases, every supported power-of-two
alignment, direct/generic variants, complete flags and values, ordered effects,
separate public C++/C ABI clients and an audited nonallocating core.
Executed modes, timings and skips are recorded in
[the verification report](verification/integer-alignment.md).
