# Class setter properties

[Static setters](cpp-class-static-setters.md) provide class-qualified writes
through ordinary checked functions without a receiver or backing global field.

Instance setters provide checked property assignment on existing class
storage profiles. A setter has one concrete value parameter and an optional `: void`
annotation. It may have a matching getter, or be write-only.

```ts
class Counter {
  state: int64 = 0

  get value(): int64 { return this.state; }
  set value(next: int64) {
    if (next < 0) { return; }
    this.state = next;
  }
}

function result(): int64 {
  let counter = new Counter();
  const original = counter;
  counter.value = 42;
  return original.value == 0 ? counter.value : 0;
}
```

The example returns `42`. Its copyable class storage has independent value
semantics: assignment updates `counter`, while `original` retains its previous
fields.
Previously saved bound methods also retain their receiver snapshot.

## Lowering and ownership

For copyable class storage, a setter becomes a private function that receives
a value snapshot of its receiver and returns the replacement class value. The caller assigns that
replacement to the mutable binding. Bare `return;` and normal fallthrough
complete this replacement. Ordinary methods and getters retain readonly
receivers; a setter may update writable fields or call another setter on
`this`. Readonly fields remain protected. Explicit rebinding or shadowing of
`this` is rejected.

Copyable receiver storage includes scalar fields, owning
strings, arrays, records, callbacks and nested copyable class values. It uses
the existing KIR value-copy, move and cleanup rules; no new memory manager or
public native-class ABI is introduced. Scalar-only replacement can compile
without heap allocation. Copies of owning strings and containers retain their
ordinary allocation costs.

Setter parameters use existing ownership inference. A `Box<T>` parameter may
be borrowed or consumed according to its body. After a consuming setter call,
the old argument cannot be reused. A consumed `BoundedBox<T>` releases its
pool slot when its owning local leaves scope. Receiver storage selects the
copyable or borrowing profile; argument modes are checked independently.

Classes with direct Box or owning-array fields use the separate borrowing
profile described below.

## Owning class receivers

Classes with direct `Box<T>` or `Array<Box<T>>` fields retain the existing
move-only owning-record storage rules. Their setters borrow the receiver
mutably and return `void` internally. They update the existing owner without
copying or consuming the class:

```ts
class OwnedCounter {
  owner: Box<int64>
  get value(): int64 { return boxRead(this.owner); }
  set value(next: int64) { boxWrite(this.owner, next); }
}

let counter = new OwnedCounter(box(20));
const before = counter.value;
counter.value += 22;
// before is 20; counter.value is 42; counter still owns its Box.
```

The compiler emits the existing KIR `borrow-mut` receiver contract for these
setters. Getters receive explicit read-only `borrow` contracts. Ordinary
methods use the [nonconsuming inferred-borrow profile](cpp-owned-methods.md).
KIR rejects consuming the receiver or mutating it from a getter, including
through resource APIs.
Ordinary free functions retain their existing inferred parameter modes.

Copyable RHS values, getter reads, arithmetic and fresh-owner construction
finish before the exclusive setter call. This allows `counter.value += x`,
`counter.value = counter.value + x` and replacement with an independently
constructed owner derived from the old receiver. Stable owner arguments retain
their normal inferred borrow or consume mode; a borrowed Box is not moved into
a temporary merely to pass it to a setter.

Replacing a writable Box field uses existing automatic owner replacement:
the incoming owner is prepared before the former owner is released. Readonly
fields still forbid storage replacement. Resource operations also require the
receiver's appropriate borrow capability. A `const` root cannot be passed to
a mutating setter, including indirectly through a helper function.

Whole-class assignment transfers an owning class rather than copying it; using
the former binding afterward is rejected. Getter results can be independent
value snapshots. Owning-class binding copies and saved bound-method snapshots
retain their move-only/capture restrictions. Nested owning aggregates, named
record partial owner moves and public native-class ABI remain separate work.
These rules add no user-facing manual allocation/free or ownership annotation.

A getter and setter for the same property must agree on the property type.
The parameter may be destructured using the existing concrete record profile.
Nested arrow functions retain their own return types and control flow.

## Supported assignment forms

- `counter.value = next` and `counter["value"] = next` on mutable local or
  parameter bindings.
- Logical compound assignment `||=`, `&&=` and `??=` through the existing
  conditional-assignment lowering, with a readable matching getter.
- Integer `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`, `^=`, `<<=` and `>>=`;
  floating/complex `+=`, `-=`, `*=` and `/=`; owning string `+=`.
- Numeric prefix/postfix `++` and `--` as statements, including for-loop
  update actions. These do not produce an expression result.
- Setter bodies with branches, switches, early returns, deferred cleanup and
  internally handled `try`/`catch` errors.

Compound updates require a matching readable getter. The reached getter runs
once, followed by the right operand and then the setter, each once. Increment
and decrement use a contextual numeric unit and one getter/setter pair. The
ordinary fixed-width wrapping, signed division and wide shift-count rules
remain in effect. Logical updates call the setter and evaluate the right
operand only when their condition requires a write.

```ts
let counter = new Counter();
counter.value += 41;
counter.value++;
// counter.value is 42; earlier copies keep their former values.
```

Writable storage paths may reach a class through ordinary record/class fields,
constant positional-tuple selectors and fixed-array indices:

```ts
let inventory = {rows: [new Counter(), new Counter()]};
const original = inventory;
inventory.rows[0].value += 42;
// inventory.rows[0].value is 42; original.rows[0].value remains zero.
```

Prefix indices are staged left to right once. The selected class value is
copied into a private receiver, updated through the ordinary setter rules and
written back to its checked original storage path. Logical assignment stages
indices before its guard and performs replacement only on a reached write.
Scalar nested updates can remain allocation-free. Owning payloads retain their
normal copy costs; unrelated owner fields in the containing record keep their
existing borrow/consume rules.
Named-record owner-field extraction by partial move remains rejected.
Consumption of separate owner arguments remains supported.

Readonly prefixes and `const` roots reject writes. A getter-produced value is
an independent snapshot, so it cannot be used as a mutable prefix. Dynamic-array
index writes retain their separate checked-container restriction. Tuple
positions must be compile-time constants; fixed-array literal bounds are
checked before lowering and runtime indices use the ordinary bounds checks.
Updates used as expression values remain rejected. Setters are not ordinary
callable method values. A write-only property cannot be read.

Setters do not propagate source errors under the current exception profile.
An internal catch may explicitly restore state before returning; there is no
automatic rollback of native side effects or of changes already made within
the private receiver snapshot. The caller receives the value produced by the
completed setter.

Generic setters, default/rest parameters, source inheritance
and nested move-only receiver storage remain outside this profile. Value-class
declarations currently belong to the entry source module; an entry class may
use imported helper functions.

See the [runnable example](../examples/class-setters.kirsrc) and
[compound-update example](../examples/setter-updates.kirsrc), with
[initial setter verification](verification/class-setters.md) and
[compound-update verification](verification/setter-updates.md).
The [nested-storage example](../examples/nested-setters.kirsrc) has its own
[verification report](verification/nested-setters.md).
The [owning-class example](../examples/owned-setters.kirsrc) is covered by the
[owning-receiver verification report](verification/owned-setters.md).
