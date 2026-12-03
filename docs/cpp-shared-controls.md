# Shared and weak handles in control flow

Immutable scalar `SharedBox<T>` and `WeakBox<T>` values can be copied,
reassigned and observed inside while/for/do loops and integer/string/boolean
switches. Their existing automatic lifetime rules now compose with those
control structures.

```ts
function result(): int64 {
  let owner = sharedBox(42)
  const observer = weakBox(owner)
  let saved = 0
  for (let i = 0; i < 2; i++) {
    switch (i) {
      case 0: {
        const alias = owner
        owner = null
        saved = weakRead(observer).value
        sharedRead(alias)
      }
      break
      default: {
        if (weakRead(observer).ok) { return 0 }
      }
      break
    }
  }
  return saved
}
```

The [runnable example](../examples/shared-controls.kirsrc) returns 42. The
case-local alias keeps the scalar alive for the first snapshot. It ends with
that case, so the next iteration observes expiration. The copied scalar
snapshot stays valid independently of later handle expiration.

## Scope and alias semantics

Copying a strong handle retains the allocation; copying a weak handle retains
its control-block identity without extending the scalar's logical lifetime.
Assigning null or a replacement automatically releases the previous handle.
Handles declared outside a loop can be rebound across iterations; copies in
an inner lexical scope keep their own lifetimes. Two weak handles of the same
allocation remain equal after expiration. Distinct expired allocations retain
different identities while their observers exist.

A switch ends its current local scope before fallthrough executes the next
body. Break, continue and return unwind the scopes they leave. A switch's
continue targets the enclosing loop and preserves for-update ordering. Returning
an observer of a local owner is valid; that observer is expired once all local
strong handles have ended. A returned strong alias instead retains ownership.
Read-borrowed parameters can return copies. Rebinding a parameter uses an
independent value copy and cannot rebind the caller's handle.

Subjects evaluate once and reached labels retain their pre-body source order.
A dynamic label may observe a weak handle; fallthrough does not reevaluate it.
Weak reads lock once and retain a pin only until the scalar snapshot has been
copied. Source code never receives an unpinned native pointer from weakRead.
An outer weak handle may be read repeatedly from a loop guard while a strong
handle is cleared in the body.

Callbacks without captures may construct their own local shared/weak handles and
use them in controls. This does not permit capturing external shared handles
or storing handle signatures as function values. Ordinary primitive captures
and the separate Box/Ref rules retain their existing contracts.

## Implementation, cost and limits

The [shared control-value admission](../kir/control_values.go) recognizes only
the already validated shared/weak scalar types. Existing expression validation,
parameter ownership inference, structured flow and C++ emission supply the
operations. No grammar, opcode, runtime join table or manual release is added.
The independent generic copyability proof is unchanged. Shared parameters still
allow only value or readonly borrow modes; move-only consume/mutable-borrow
modes do not become valid for shared handles.

The native representation remains `std::shared_ptr<const T>` /
`std::weak_ptr<const T>`. Sharing is explicit: programs using ordinary Box values
acquire no reference-count work from this feature. Shared copies/read locks have
normal reference-count costs. No allocation is required merely to copy or
observe an existing handle; exact allocation-count evidence is recorded for the
executed toolchain rather than promised as an ABI guarantee.

Payloads comprise boolean, fixed-width integers, `float32`, `float64` and concrete scoped native enums. Records/arrays/containers of
handles, shared captures, shared generic specializations, public/native handle
ABI, mutable or graph payloads and exceptional outer-handle rebinding remain
unsupported. Scalar payloads cannot form strong ownership cycles. The hosted
heap/exception requirement is unchanged; bounded Box slot settings do not bound
shared allocations, and strict freestanding still rejects them.

See [shared boxes](cpp-shared-boxes.md) for operations and cycle policy, and the
[verification report](verification/shared-controls.md) for Go comparisons,
allocation counters, checker scope and memory-tool results.
