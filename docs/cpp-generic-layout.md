# Generic C++ layout queries

Numeric type parameters can be used in `sizeOf<T>()`, `alignOf<T>()` and
`offsetOf<Record>(field.path)`. The supported constraints are `integer`,
`signedInteger`, `unsignedInteger`, `number` and `floating`. Fixed arrays and
structural records may recursively contain these parameters, concrete numbers
and booleans.

```ts
function payloadOffset<T extends number, U extends number>(a: T, b: U): int64 {
  staticAssert(sizeOf<T>() > 0 && alignOf<U>() > 0);
  return offsetOf<{ header: uint8, payload: { a: T, b: U } }>(payload.b);
}

function result(): int64 {
  return payloadOffset(int8(0), float64(0.0));
}
```

The ordinary generic call determines the concrete types. Layout queries have
no runtime operands: they neither construct a value nor evaluate a field
access. The target C++ compiler evaluates the layout after substitution,
including dependent `staticAssert` expressions when their template is
instantiated. Generic layout assertions are not evidence that every possible
instantiation has been compiled. Type defaults, concrete callbacks and source
imports/re-exports use the existing generic machinery.

KIR retains ordinary layout operations and normalized parameter type arguments.
Its validator independently checks the enclosing function's constraints.
Nested offsets sum the checked field offsets. C++ emission uses a local type
alias inside a capture-free constexpr expression, so a record with several
template arguments remains a single argument to C++'s `offsetof` macro.
No runtime type dictionary, allocation, lifetime exemption or manual memory
management is introduced.

An unconstrained parameter, `ordered` or `comparable` does not prove this
representation: those constraints may admit strings or other unsupported
values. Such layout queries reject even if the current call happens to use an
integer. Strings, dynamic containers, callbacks and owning/reference values
remain outside the layout-query profile. Invalid paths, runtime operands and
the existing nesting/storage limits retain normal compiler diagnostics.
Generic numeric constraints do not prove a fixed bit width; symbolic
`bitCast<T>`, bit casts from symbolic numeric operands and endian conversions
requiring a symbolically sized byte array remain rejected.

The result describes generated C++ storage, including padding and canonical
record field order. It does not establish packed storage, serialized size or
foreign C/C++ ABI compatibility. Empty C++ records and zero-length arrays have
nonzero size, unlike Go's zero-sized objects. Cross-target layouts and
freestanding floating support require their own target evidence and policies.
The retained Go emitter rejects C++ layout queries.

The native test matrix covers all 100 ordered pairs of eight integer and two
floating types, plus ten narrower-constraint forwarding cases, with twenty
observations per case. A handwritten Go implementation supplies native layout
expectations for the common nonempty value subset; empty-object size/alignment
positivity is a separate C++ contract. It also checks three default/callback results and
dependent assertions. Compiler acceptance/rejection inputs run under the
memory tools described in [compiler verification](koichiro-compiler-verification.md).
