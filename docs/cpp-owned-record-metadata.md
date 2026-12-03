# Mutable metadata in owning records

Supported flat owning records can update their ordinary copyable fields while
retaining their Box owners:

```ts
type Counter = { value: Box<int64>, total: int64 }

function add(counter: Counter, amount: int64): void {
  counter.total += amount
}

function result(): int64 {
  let counter: Counter = { value: box(2), total: 38 }
  add(counter, 2)
  return counter.total + boxRead(counter.value) // 42
}
```

The compiler infers a call-scoped mutable borrow for the containing record.
Generated C++ uses a reference to existing storage. Updating metadata does not
copy, move or allocate a Box. Direct, forwarded and recursive calls propagate
the mutation effect. A function that later returns or otherwise transfers its
record consumes it; consumption takes precedence over mutation.

## Copyable field paths

Metadata uses the existing checked value-write operations. Supported paths can
reach ordinary scalar/string fields, nested copyable records and fixed-array
elements. Assigning a complete independently owned `Array<T>` or Map field
retains their ordinary value semantics. Compound updates retain their existing
operator and static-type rules.

```ts
record.total += boxRead(record.value)
record.label += "!"
record.meta.ready = true
record.rows[index] ^= mask
record.items = append(record.items, record.total)
record.lookup = mapSet(record.lookup, "total", record.total)
```

These examples assume appropriately typed declared fields and a mutable record
binding. Existing string, array, Map and nested-record snapshots remain
independent after a field update. This is statically typed value storage, not
JavaScript reference sharing or dynamic object shapes.

Each index selector is evaluated once in path order, before the RHS. The RHS
finishes before the checked destination is accessed and changed. It may read
the target record's metadata or Box payloads. A called mutation or consumption
of that same record in a selector or RHS is rejected; use a preceding statement
when a separate update is intended. Calls operating on independent owner roots
may supply selector/RHS values. Bounds checks and arithmetic behavior remain
those of ordinary checked value writes.

## Ownership boundaries

A write requires an existing mutable root. Const records, explicitly
read-borrowed KIR parameters and records already possibly transferred are
rejected, even when the field being written is copyable. Overlapping mutable
and read uses in one ordinary expression or call are rejected at whole-record
granularity. Writing metadata does not reinitialize a moved record; construct
or transfer a new whole record into a mutable binding first.

Metadata writes do not extract Box owners. Updating a Box's payload uses
[stable field borrowing](cpp-mutable-owner-fields.md); replacing its allocation
uses [whole Box field replacement](cpp-owner-field-replacement.md) or whole-record
construction/transfer/[spread](cpp-record-spread.md#whole-owning-record-operands). Partial owner moves,
nested owning records, owner containers, owner-bearing loop backedges,
escaping mutable references and public owner ABI types retain their existing
restrictions. Hosted scalar Box allocation remains outside the strict
freestanding profile. Checked bounded observations can supply copyable values
without changing zero-capacity behavior.

The frontend already lowers field/path assignments to KIR. The
[metadata admission and flow checks](../kir/owned_record_writes.go) preserve ownership
while the ordinary path validator and emitter handle types, operators,
selectors and storage. No source syntax, opcode or manual release operation is
added. See [verification](verification/owned-record-metadata.md) for the tested
corpus, memory-tool results and progress accounting.
