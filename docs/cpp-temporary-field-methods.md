# Fields of temporary owners in instance calls

An owning instance method can receive a field directly from a factory or
constructor result. The compiler retains the complete independent record
through the call and releases its remaining fields automatically.

```ts
type Resource = { owner: Box<int64>, spare: Box<int64> };
function resource(value: int64): Resource {
  return { owner: box(value), spare: box(99) };
}
class Counter {
  owner: Box<int64>;
  Read(): int64 { return boxRead(this.owner); }
  Adopt(next: Box<int64>, add: int64): int64 {
    this.owner = next;
    return this.Read() + add;
  }
}
function result(): int64 {
  let counter = new Counter(box(20));
  return counter.Adopt(resource(22).owner, counter.Read());
}
```

This returns `42`. `resource(22)` runs once before `counter.Read()`. Its
`owner` moves into the method at final invocation; its `spare` remains live
through that invocation and is then released. The adopted Box survives in
`counter`. No owner clone or additional heap control block is introduced.

## Passing and evaluation

The method body determines readonly borrowing, mutable borrowing or consumption
of the field. Both direct Box fields and owning-array fields qualify. A
returned independent owner can outlive the temporary record from which it came.
For mutable borrowing the compiler owns a mutable temporary root, even if the
factory's source was originally bound with `const` and transferred normally.

Evaluation creates a fresh receiver first, or retains a named receiver's stable
binding. Explicit arguments then finish in source order. A projected temporary
argument materializes its entire root at its argument position. Once all
independent arguments finish, the compiler binds fields and performs the final
borrows and transfers. Root destruction follows that invocation. Multiple
independent field roots and a mixture of temporary and stable named field
arguments use the same sequence.

A root factory may complete a permitted mutation of the receiver before later
value arguments observe it. Consuming that receiver instead makes the final
receiver binding invalid. Transfers used to create a temporary root also
invalidate their original source names before later arguments are checked.
An enclosing expression retains those effects for its ordinary alias checks.

Existing conditionals can select a whole record before field projection. If a
branch transfers a named owner, the source retains the usual conservative
post-selection moved state. Forwarding factories, owning record spreads,
constructors, existing defaults and closed generic copy-value arguments compose
with these rules. Native and bounded arguments retain explicit resource modes.

## Current boundary

Only direct Box/owning-array fields of an independently materializable whole
owning record use this profile. It does not enable partial moves from a named
record: `counter.Adopt(named.owner, value)` still rejects when `Adopt` consumes
that field. Borrowing a named field uses the
[stable field profile](cpp-field-owner-methods.md).

Nested projected roots, symbolic generic ownership and borrowed reference
results retain their separate restrictions. Existing const receiver, live-view,
NoConsume and post-transfer checks remain in force. Native imports retain their
explicit ownership/escape contracts.

See the [CLI example](../examples/temporary-field-methods.kirsrc) and
[verification report](verification/temporary-field-methods.md).
