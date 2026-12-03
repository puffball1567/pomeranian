# Taking ownership of a temporary record field

A scalar Box can be moved out of an independent temporary owning record:

```ts
type Item = { value: Box<int64>, other: Box<int64> };
function Make(): Item {
  return { value: box(40), other: box(41) };
}
function Pick(): Box<int64> {
  return Make().value;
}
function result(): int64 {
  const value = Pick();
  return boxRead(value) + 2;
}
```

The [standalone example](../examples/field-extraction.kirsrc) returns 42. The
selected Box becomes an independent owner; the remaining fields of the
intermediate record are released automatically. No manual release is required.

## Transfer contexts and lifetime

Supported temporary bases include record constructors, independent factories,
nested owning calls, spreads/merges and whole-record selections. Their direct
scalar Box fields may supply local initialization, reassignment, returns,
consuming parameters, owner selections, new record fields and existing Box
field replacement. Result ownership is represented by the existing Box type.

For a checked consuming call, ordered staging materializes the whole record
before later argument evaluation. The chosen field moves only at the final
invocation. The other fields remain in the record local and are released after
the call; the moved-from field does not release the destination's allocation.
Borrowing and mutable borrowing retain their existing field-reference behavior.

A standalone value transfer uses the C++ rvalue field directly. The destination
receives the Box and the temporary record's other fields are destroyed at the
full-expression boundary. A returned Box remains alive independently of the
record that supplied it.

Selecting an existing whole record first transfers that record into an
independent result. Every possibly selected source is unavailable until
reinitialized. Extracting one field from that result does not make the original
record's other fields available again. A borrowed or observed source cannot be
transferred, and a sibling expression cannot use a source being selected.

## Restrictions

Direct extraction from a named existing record remains rejected. Moving one
field would leave a source-visible partially moved record, which requires a
different field-state model. Whole-record transfers can still use the existing
owning calls and selections. Stored/escaping references to temporary fields,
nested owning storage, arrays of Box owners, unsupported resource/symbolic
factory signatures and public owner ABI retain their restrictions.

Replacing a Box field cannot consume or mutate the containing target record
while preparing its RHS. Static source-transfer checks cover selection followed
by field extraction, as well as the existing direct calls and whole-owner moves.
Live references and readonly target bindings retain their normal protection.

Only direct scalar Box fields of supported flat owning records are covered.
Generic copy fields keep their existing value behavior; the added C++ move rule
applies to concrete scalar owner fields in consuming contexts. Borrowed calls
do not detach the field from its temporary record.

## Implementation and cost

[Temporary field eligibility](../kir/temporary_owner_fields.go),
[owner selection](../kir/owner_selection.go) and
[source-use analysis](../kir/ownership_effects.go) establish when a whole
independent record can supply a field owner. [Call staging](../kir/call_arguments_cpp.go)
retains the record and [final call emission](../kir/emit_cpp_expression.go)
moves a consuming field reference at invocation. Existing validation and
storage rules remain authoritative.

The implementation adds no allocator, reference count, runtime wrapper or
manual memory-management API. Moving a Box transfers its existing storage;
record construction, copied values and factory results keep their normal costs.
The allocation comparison uses equivalent handwritten C++ record locals and
moves. It is not a throughput, universal move-elision, heap-bound or WCET claim.
Hosted record Boxes remain hosted.

See the [verification report](verification/field-extraction.md) for finite Go
comparisons, allocation evidence, separate clients and memory-tool scope.
