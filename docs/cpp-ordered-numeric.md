# Ordered generics and numeric bounds

`T extends ordered` admits the eight fixed-width integer types, `float32`,
`float64`, owning byte strings and
[checked scoped native enums](cpp-enum-ordering.md). It enables `==`, `!=`, `<`, `<=`, `>` and
`>=` between operands of the same type. It does not enable arithmetic,
bit operations, coercion, operator overloading or JavaScript truthiness.
Booleans, complex numbers, arrays, records, functions and resource handles do
not satisfy this constraint.

```ts
function lower<T extends ordered>(left: T, right: T = left): T {
  return left <= right ? left : right
}

function result(): int64 {
  return lower(42, 70)
}
```

Integer constraints imply `ordered`, which implies `comparable`. Forwarding
works in that direction. An unconstrained or merely comparable parameter
cannot be forwarded to an ordered function. Bodies and type defaults are
checked even when unused; a concrete integer call cannot justify arithmetic
in a function declared with `ordered`.

[`number` and `floating`](cpp-numeric-generics.md) add arithmetic capabilities:
integer/floating constraints imply `number`, which implies `ordered`.

Existing type inference, type-parameter defaults, value-parameter defaults,
fixed/dynamic array element positions, rest packs and copyable loops retain
their limits. A concrete generic function value can be explicitly specialized
or inferred from its full signature. [Generic record parameters/results](cpp-generic-records.md)
support recursively copyable constrained fields. Polymorphic function values
and generic overload groups remain unsupported.

Conditional expressions can return a direct parameter proven copyable by an
integer, comparable or ordered constraint. An unconstrained parameter cannot
be selected as a result, and existing owner-bearing operand restrictions still
apply. The selected branch alone executes.

The frontend normalizes its private type tags to KIR `parameter:T`, carrying
`ordered` on the declaration. C++ emission uses a concept restricted to the
eleven ordinary scalar types and the checked module's explicit native enum
identities. This adds no boxed comparison runtime or new ownership
mode. Owning strings and arrays retain the ordinary automatic value policy.

## Standard bounds functions

```ts
import { clamp, inRange } from "std/numeric"

function example(value: float32): float32 {
  return clamp(value, float32(-1.0), float32(1.0))
}

function word(value: string): string {
  return clamp(value, "a", "z")
}
```

Both functions use `T extends ordered = int64`. All three arguments must have
one exact type. Existing int64 calls and an uncontextualized function reference
retain their int64 default; a typed function reference can select another
admitted type. There is no automatic widening between integer widths or
between integers and floats.

For non-NaN operands, endpoints are normalized, so reversed bounds work.
`clamp` returns the input when it is inside the inclusive interval, otherwise
the applicable endpoint. Equal values preserve the selected operand's bits,
including the input's signed zero. `inRange` tests the inclusive interval.

If any operand is NaN, `clamp` returns the first NaN in value/lower/upper order,
preserving that operand's payload and sign bits. `inRange` returns false if
any operand is NaN. `ordered` describes comparison operators, not a total
order: IEEE unordered comparisons remain unchanged. No NaN canonicalization
or floating arithmetic is required by these functions.

Strings compare lexicographically as unsigned bytes, including embedded NULs.
They do not use Unicode collation, locale rules or JavaScript UTF-16 ordering.
The returned string is an ordinary owning value.

## Verification

`TestCPPFrontendOrderedNumeric` compares seven complete selected values and
eight comparison flags for every one of eleven types against handwritten Go.
Its 308 input triples include integer boundaries, reversed/equal bounds,
infinities, quiet/signaling NaN payloads, signed zeros, deterministic random
bits, empty strings, NUL bytes, non-ASCII bytes and long owning strings.
It exercises direct/imported calls, default adapters, dependent type defaults,
concrete callbacks and rest-loop forwarding. KIR round trips and rejected
type/operation/forwarding cases are checked before native execution.

The suite requests Clang O0/O2 UBSan, GCC UBSan, ASan/UBSan, LSan subject to an
independent runtime control, and full Valgrind. Accepted and rejected compiler
inputs receive separate memory checks. Executed results and tool limitations
are recorded in [the verification report](koichiro-compiler-verification.md).
