# Borrowing fields of temporary owning records

A checked direct call can borrow a scalar Box field of an independent record
without an explicit record binding:

```ts
type Item = { value: Box<int64>, other: Box<int64> };
function Make(value: int64): Item {
  return { value: box(value), other: box(value + 1) };
}
function Increment(value: Box<int64>, amount: int64): int64 {
  boxWrite(value, boxRead(value) + amount);
  return boxRead(value);
}
function result(): int64 {
  return Increment(Make(40).value, 2);
}
```

The [standalone example](../examples/temporary-fields.kirsrc) returns 42.
Readonly and mutable parameters use the inferred borrow mode.
[Consuming temporary fields](cpp-field-extraction.md) can also move into a
receiving owner while the containing record releases its remaining fields.

## Whole-record lifetime

Argument staging materializes the entire independent record once, in operand
order. Its other Box owners and ordinary copied fields remain alive alongside
the borrowed field while later arguments are evaluated and until the call
finishes. The call uses a reference to the field in that local record. It does
not copy the Box or transfer the field out of the record.

Eligible bases include record constructors, record spreads/merges, independent
owning factories, nested owning calls and conditional selection of whole
records. Selecting an existing record transfers its whole ownership into the
independent temporary. Every possibly selected source becomes unavailable until
reinitialized, even when the receiving function borrows only one field.

An independent result can be borrowed mutably even if the selected source had a
readonly binding. Direct mutation through the original readonly binding remains
rejected. Selection cannot transfer an observed or borrowed source. Existing
whole-record alias and live-reference checks remain active: selecting a record
for one argument cannot coexist with another use of the original source in a
sibling argument.

Cleanup completes at the caller's full-expression boundary. A factory may return
a new Box, bounded token or native object whose lifetime is independent of its
input field; that result then follows its own existing ownership rules.

## Composition and limits

Calls can combine independent fields from different record temporaries with
ordered scalar values, copied closed generic values, local callbacks and loop
calls. Native and bounded factories use the same concrete call-signature proof.
Scalar field observations retain their existing rule: a temporary used only to
produce a copied scalar ends before subsequent staged operands. A borrowed owner
field instead retains its whole record through invocation.

Only direct scalar Box fields of supported flat owning records are covered.
Named-record partial consumption/extraction, stored or escaping references to a temporary,
resource/symbolic generic signatures, unsupported factory input lifetimes,
indirect owner signatures and public owner ABI retain their restrictions.
Direct mutation primitives such as `boxWrite` still require their existing
stable receiver; this extension stages field arguments to checked functions.

The [eligibility rule](../kir/temporary_owner_fields.go) is based on types and
expression structure rather than source names. [Call staging](../kir/call_arguments_cpp.go)
reuses the ordinary record local and field reference. [Ownership validation](../kir/ownership_validate.go)
and [source-use analysis](../kir/ownership_effects.go) retain the original record's
transfer effects and reject partial ownership transfers.

No allocator, reference count, runtime wrapper or manual management API is added.
The record's own construction and copied payloads keep their normal costs. The
allocation probe compares equivalent handwritten C++ record locals and field
references; it does not establish a universal move-elision, throughput, heap
limit or WCET guarantee. Hosted record Boxes remain hosted.

See the [verification report](verification/temporary-fields.md) for Go comparisons,
allocation counters, separate clients and memory-tool scope.
