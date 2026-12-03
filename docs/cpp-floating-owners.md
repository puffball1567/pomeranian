# Floating payloads in automatic owners

The hosted C++ profile accepts concrete `float32` and `float64` payloads in
`Box<T>`, `BoundedBox<T>`, `Ref<T>`, `SharedBox<T>` and `WeakBox<T>`.
These payloads use the existing automatic lifetime and borrow/consume rules.
There is no application `free`, `delete` or release operation.

```ts
function result(): int64 {
  let measurement = box(1.5)
  {
    const view = boxRef(measurement)
    const snapshot = refRead(view)
    if (!snapshot.ok) { return 0 }
  }
  boxWrite(measurement, 3.5)
  return boxRead(measurement) == 3.5 ? 42 : 0
}
```

Construction, updates and handle comparisons require matching payload widths.
Use `float32(value)` or `float64(value)` explicitly for numeric conversion.
`bitCast<float32>(uint32Bits)` and `bitCast<float64>(uint64Bits)` construct exact
IEEE representations when bit identity matters. Storage and matching-width
reads copy the representation; they do not canonicalize NaNs, clear a negative
zero or perform cross-width conversion. Arithmetic continues to use the
separate [floating-point contract](cpp-source-overview.md#floating-point-values).
Exact transport follows the existing [bit-pattern profile](cpp-floating-bits.md)
under the default nontrapping floating environment. It is not a promise about
arbitrary arithmetic, foreign implementations or untested target ABIs.

Box payloads can be read, updated, borrowed locally, moved through private
functions and stored as direct fields of owning records. Extracting a direct
field from an independent temporary record follows the existing
[field-transfer rules](cpp-field-extraction.md). A live Ref prevents mutation
or consumption of its owner; a copied snapshot outlives that lexical borrow.

Bounded boxes use the build-configured scalar pool, shared by integer and
floating widths. Exhaustion returns absence without heap allocation. An absent
read returns `{ok: false, value: +0}`. Moving and dropping a token retains the
same slot ownership and automatic reuse rules. A successful floating read or
write copies only that payload's width; mixed-width reuse is supported.

Shared payloads remain immutable. Copies keep an allocation alive; weak handles
retain control-block identity after expiration. Empty/expired reads return a
positive-zero snapshot. Handle equality tests allocation/control-block identity,
so distinct allocations containing the same NaN remain distinct handles.
There is no new reference-count work for ordinary Box values or scalar values.

IEEE binary32/binary64 platform checks and rejection of fast/finite-only math
apply even when a floating handle appears only in an unused signature or an
otherwise unused null declaration. This profile remains hosted; bounded pool
capacity does not bound unrelated Box or shared allocations.

Generic, complex, aggregate and resource payloads are not added. Shared-handle
aggregate storage, escaping Ref values and public native owner ABI retain their
existing restrictions. [Floating tasks and channels](cpp-floating-concurrency.md)
provide a separate synchronized communication profile. Private
owners can be used behind exported value functions and scalar C ABI entries.

The [verification report](verification/floating-owners.md) records independent
Go bit-pattern comparisons, allocation observations and the exact memory-tool
scope. The runnable source example is
[floating-owners.kirsrc](../examples/floating-owners.kirsrc).
