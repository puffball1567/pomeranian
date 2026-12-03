# Owned byte strings

`Box<string>` owns an independently managed string, using the existing hosted
Box ownership policy. `Array<Box<string>>` and private owning-record fields
support the same payload. Strings remain byte sequences: embedded NUL and
arbitrary bytes, including invalid UTF-8, are preserved. Unicode APIs retain
their own validation rules.

```ts
let title: Box<string> = box("draft");
const original = boxRead(title);
boxWrite(title, "ready");
// original is still "draft"; title contains "ready".

let items: Array<Box<string>> = [title, box("skip")];
const suffix = "!";
arrayBoxTransform(items, (value: string): string => value + suffix);
arrayBoxRetain(items, (value: string): boolean => value == "ready!");
```

Reading returns an independent string value. Updating a Box replaces its
payload, retaining the Box allocation. Transferring the owner moves the Box
handle without copying either its string object or character buffer. Scope
exit releases the Box and any remaining character allocation automatically.
Users do not call allocation/free operations or write lifetime annotations.

## Read-only lexical references

`Ref<string>` observes an existing Box under the existing read-only lexical
reference rules. `refRead` returns `{ok: boolean, value: string}` with an
independent string snapshot. An absent reference returns false and an empty
string. Reference identity and presence retain their ordinary rules.

```ts
let title = box("draft");
let snapshot = "";
{
  const view: Ref<string> = boxRef(title);
  snapshot = refRead(view).value;
}
boxWrite(title, "ready");
// snapshot remains valid after the reference scope and payload replacement.
```

Live observations prevent mutation and owner movement. References cannot
outlive their lexical owner, escape as function results or be stored in
untracked aggregate/callback environments. Record-field references obey the
same restrictions. This exposes a checked string value, not a raw character
pointer or a view into mutable string storage.

## Arrays, functions and modules

All connected [Box array operations](cpp-owned-arrays.md) accept string
payloads: construction, reads/writes/replacement, push/insert, destructive
extraction, layout operations, inter-array transfers, consuming transforms,
capacity preparation and payload callbacks. Array moves and handle-only
rearrangements preserve existing character buffers. Returned string values
remain independent after their source owner is changed or destroyed.

Borrowing and consumption are inferred through private functions and record
fields. Source modules can export/re-export/import concrete `Box<string>`,
`Ref<string>` and `Array<Box<string>>` aliases and private helper functions.
Standalone reference aliases create no reference storage and extend no lifetime.
Aliases embedding references in aggregates or callable signatures remain
rejected. Publishing a source alias does not publish a native owner ABI. C ABI owner
transport and escaping references remain rejected.

## Allocation behavior and scope

Construction and writes move their private payload temporaries into storage;
staged array writes and callback arguments likewise move their once-used value
temporaries. This removes redundant character-buffer copies without changing
the independent-copy policy for existing string bindings or returned values.

Long strings can allocate character storage in addition to the Box allocation.
Reads, reference snapshots and callback payloads have ordinary string-copy
costs. A callback receives an independent value snapshot, not a borrow into an
owner; that snapshot is moved into its callback frame rather than copied again.
Callback bodies and capture copies can perform their own allocations.

With sufficient vector capacity, owner insertion, transfer and exchange do not
allocate/copy Box or character storage. Destruction releases both the owner and
its payload. Exact allocation counts depend on the C++ library and workload;
[executed probes](verification/string-owners.md) record the tested long-string
cases separately from scalar-owner measurements.

The feature requires hosted memory. `BoundedBox`, `SharedBox` and `WeakBox`
retain their fixed numeric/boolean payload contracts; strings do not acquire
a bounded-memory or shared-ownership guarantee through this extension.
Aggregate/nested Box payloads remain separate work. Signature-only dependencies
still request the string headers and hosted policy, even for unused functions.

See the [runnable example](../examples/string-owners.kirsrc) and
[verification report](verification/string-owners.md).
