# Structural record spread

Record literals accept other record values as spread operands:

```ts
const base = { value: 1, rows: [2, 3] };
let updated = { ...base, value: 9, enabled: true };
updated.rows[0] = 7; // base.rows[0] remains 2
```

Operands and explicit field expressions are evaluated once in source order.
Later segments override earlier fields with the same name. Overwritten inputs
are still evaluated, including their errors. Layout is canonical and independent
of construction order; property enumeration order is not a language feature.

This is value composition, not JavaScript object/reference sharing. Existing
strings, arrays, nested records and capture-free function-pointer fields retain
their value semantics. The operation does not expose prototypes, getters,
computed property names or dynamic object shapes. Only structural records can
be spread; arrays, strings and scalar values are rejected.

The final type is the union of field names with each field's last supplied type:

```ts
const original = { value: 1 };
const text = { ...original, value: "ready" }; // { value: string }
```

All types remain statically known; changing a field's type during construction
does not make that field dynamically typed afterward. An explicit annotation
must match the final record exactly. Ordinary segments inside a spread literal
are inferred independently, rather than taking contextual types from the final
annotation. Use explicit narrow values where needed:

```ts
const initial = { byte: uint8(1) };
const result: { byte: uint8 } = { ...initial, byte: uint8(2) };
```

An empty record can be spread. Adjacent explicit fields retain the ordinary
duplicate-name rejection rule; overwrites across spread segments are supported.
The source literal supports at most 64 field/spread entries, and the resulting
union at most 64 fields. Existing aggregate storage/type-encoding limits remain
in force, including for intermediate inputs. Immutable capture, callback and
record-rest composition use their existing lifetime rules.

The frontend groups ordinary fields into record segments. KIR `record-merge`
accepts 1..64 record arguments and verifies their last-field-wins result type
and metadata. For copyable inputs, C++ emission snapshots each segment in
order, then copies the selected fields into the result. Supported whole owning
inputs instead transfer their final fields as described below. No dynamic property table or user-managed release is added;
string copies can allocate. Segment snapshots and result copies have storage
and performance costs that remain optimization work, not target budget proofs.

The retained Go emitter rejects `record-merge`. Handwritten Go value construction
and updates supply an independent behavioral oracle for the C++ output.

## Whole owning record operands

Hosted C++ output also accepts supported flat records containing scalar `Box`
fields. Spreading such a record **consumes the entire source**:

```ts
const original = { owner: box(1), tag: 2 };
const updated = { ...original, tag: 41 };
return boxRead(updated.owner) + updated.tag; // 42
```

The final fields move from the last segment supplying each name. Overwritten
owners remain in their segment snapshots and are released automatically when
the spread expression finishes. Replacing every owning field with a copyable
value produces an ordinary copyable result; replacing a Box with another scalar
Box payload type also determines the final static type. No manual release or
partially initialized Box is exposed.

A metadata read in an earlier segment is completed before the whole source is
transferred:

```ts
const original = { owner: box(1), tag: 2 };
const updated = { prior: original.tag, ...original, tag: 42 };
```

Reading `original` after its spread, spreading it twice, or updating an owning
binding from itself is rejected. For a dependent override, compute the new
metadata before consuming the record:

```ts
const next = original.tag + 1;
const updated = { ...original, tag: next };
```

Consuming function parameters and whole-record returns or lazy selections use
the existing moved-state checks. This does not enable partial field moves,
escaping mutable references, nested owning records, owner containers or public
owner ABI types. [Stable mutable Box field borrows](cpp-mutable-owner-fields.md)
may precede a whole-record spread without transferring the source. Owning spread remains a hosted feature; it does not make the scalar
Box allocator suitable for a freestanding profile. See the
[verification record](verification/owned-record-spread.md) for exercised cases
and memory-tool outcomes.
