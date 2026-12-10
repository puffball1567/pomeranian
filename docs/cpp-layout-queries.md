# C++ value layout queries

`sizeOf<Type>()` returns the generated C++ type's size in bytes;
`alignOf<Type>()` returns its alignment in bytes. Both return `int64` values.
`offsetOf<Type>(field.path)` returns a named member's byte offset from the
record, native struct or native union's start, also as `int64`.

```ts
type Packet = { count: int64, ready: boolean };
function result(): int64 {
  const stride = sizeOf<Packet>();
  const alignment = alignOf<Packet>();
  return stride + alignment;
}
```

```ts
type Payload = { count: int64, ready: boolean };
type Packet = { tag: uint8, payload: Payload };
function result(): int64 {
  return offsetOf<Packet>(payload.count);
}
```

Offset paths are field names, not runtime expressions. They may traverse nested
value records; the final field may itself be an array or record. Intermediate
array indices, pointer dereferences, missing fields and empty paths are rejected.
The generated expression sums `offsetof` values for the checked members.
For a native scalar union, `offsetOf<Payload>(member)` returns the offset of
that member in the shared storage. This type query can name any declared member.
No record instance is created or accessed. Ordinary calls named `offsetOf(...)`
still resolve as user functions.

These are type queries: no operand is constructed, read or evaluated, and no
allocation is introduced. Aliases, fixed arrays, nested arrays and structural
value records of fixed-width integers, floats and booleans are supported.
[Numeric-constrained generic parameters](cpp-generic-layout.md) also work in
these shapes, including dependent `staticAssert` conditions. Void, callbacks,
owned values and records/arrays containing unsupported fields are rejected.
Existing source type nesting/storage limits still apply. Ordinary calls named
`sizeOf(...)` or `alignOf(...)` remain ordinary function calls; their type-query
forms require angle brackets and an empty argument list.

KIR carries a type argument, an optional checked field path, and no runtime
operands. C++ emission uses `sizeof`, `alignof` or `offsetof` on the generated
representation, so evaluation belongs to the target
C++ compiler rather than the frontend host. The retained Go emitter rejects these
operations instead of substituting potentially different Go layouts.

Results include padding and follow generated representation, not source field
order or serialized size. Record fields use the existing canonical ordering.
A [native struct](cpp-native-structs.md) preserves its declared field order.
An empty record or zero-length std::array is a C++ object with nonzero size;
zero-length std::array alignment also need not equal its element alignment.
Do not infer Go/JavaScript sizes or C-array equivalence. Values may differ across
platforms and standard libraries. These queries do not provide packed
records, C ABI compatibility, MMIO access, pointer arithmetic, allocation budgets
or WCET guarantees. Explicit target profiles still require compatible compiler
flags; the queries do not select a target or sysroot.
