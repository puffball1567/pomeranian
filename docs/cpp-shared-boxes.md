# Immutable shared boxes and weak observations

`SharedBox<T>` is an automatically managed, nullable owner of an immutable
scalar. Copying a handle shares the same allocation. `WeakBox<T>` retains its
identity without keeping the scalar logically alive. Both release their own
runtime ownership automatically; there is no user `free`, `delete` or release API.

```ts
function result(): int64 {
  let owner = sharedBox(42);
  let alias = owner;
  const observer = weakBox(owner);

  owner = null;
  const live = weakRead(observer); // {ok: true, value: 42}
  alias = null;
  const expired = weakRead(observer); // {ok: false, value: 0}

  return live.value + expired.value;
}
```

This is an explicit sharing feature, not a replacement for ordinary values,
move-only `Box<T>` or the build-sized `BoundedBox<T>` pool. Programs that do not
use shared boxes acquire no shared-reference-counting work from this feature.

## Available operations

| Operation | Result |
| --- | --- |
| `sharedBox(value)` | A `SharedBox<T>` with a new immutable scalar; allocation failure returns an empty owner. |
| `sharedHas(owner)` | Whether a strong handle is nonempty. |
| `sharedRead(owner)` | A copied `{ok, value}` snapshot; empty means `ok:false` and the scalar zero value. |
| `weakBox(owner)` | A `WeakBox<T>` observing a checked SharedBox variable; an empty owner produces an empty observer. |
| `weakRead(observer)` | A checked snapshot obtained by locking once and retaining that pin until the scalar copy is complete. |
| `sharedEqual(a, b)` | Allocation identity for matching strong handle types; two empty handles compare equal. |
| `weakEqual(a, b)` | Control-block identity, even after expiration; expired observers of different allocations are not equal. |

Payloads comprise boolean, the eight fixed-width integer types, `float32`, `float64` and concrete scoped native enums.
Constructors infer their payload or use an explicit `SharedBox<T>` context.
Strong and weak aliases may appear in ordinary function parameters/results,
local copies, assignment, lexical scopes, if/else joins and matching-type
conditional expressions. [Loop and switch controls](cpp-shared-controls.md)
preserve these copy/replacement rules across scopes and jumps. A function can
return a copy of a read-borrowed strong handle. Rebinding a parameter instead uses its own value copy and cannot rebind
the caller's handle. Source-module function imports preserve these types.

Standalone `SharedBox<T>` / `WeakBox<T>` type aliases can also be exported and
imported between source modules. Publishing an alias creates no handle or
allocation and does not permit aggregate/callback embedding or public native
handle ABI. The same standalone alias rule applies to `BoundedBox<T>`.

`null` needs a contextual `SharedBox<T>` or `WeakBox<T>` type. Assigning null is
ordinary automatic owner replacement. Strong handles also support `== null`
and `!= null` presence tests. Weak presence is observed with `weakRead`; weak
`== null` is rejected because an empty control block and an expired allocation
have different identity semantics. Use the named identity operations for two
handles rather than binary `==`/`!=`.

`weakBox` requires a variable rather than a temporary owner. This prevents
temporary-lifetime and argument-staging differences from silently changing when
an observation expires. A function returning an observer of its local owner
returns a valid, already-expired observer, not a dangling pointer.

## Safety, cost and cycle policy

The native representation uses `std::shared_ptr<const T>` and
`std::weak_ptr<const T>`. Scalar payloads cannot be mutated through this API.
Readonly direct-call parameters infer native const-reference borrowing, while
stored/returned handle copies retain shared ownership. Weak reads do not return
raw references, and no source operation dereferences an unpinned weak pointer.
Generated shared/weak function seams and runtime read/identity helpers carry
Koichiro borrow contracts derived from those rules. Annotations do not suppress
findings or stand in for native execution and leak checks.

Creation requires a hosted heap and C++ exception support. The private factory
catches `std::bad_alloc` and returns an empty handle; fixed scalar payloads have
no user constructor that can throw another exception. This internal allocation
handling does not add source throw/catch support. Copies and weak observations
do not allocate new payloads. Reference-count work is not claimed to be free,
lock-free or suitable for a hard-real-time budget. The bounded-box slot setting
does not constrain shared-box allocations.

The configured native allocation test checks one combined allocation per
creation, no new allocation for copies/observers, and cleanup after the final
weak observer disappears. These are executed toolchain observations, not a
layout or allocation-count ABI guarantee for every C++ standard library.
With combined storage, weak handles can retain the control-block allocation
after the scalar has expired; this is normal weak-pointer storage, not continued
logical payload ownership.

The initial cycle policy is enforced structurally: payloads are scalar and
cannot contain strong/weak handles or records. Therefore this feature cannot
form strong ownership cycles. Nested owners, general payloads, shared mutable
state, owner aggregate storage, callbacks/captures, generic specializations and
public/native handle ABI remain rejected. Loop/switch control lifetimes have
their separate checked composition contract.
This is not a general cycle collector or a claim about foreign C++ graphs.

Shared/weak representations remain private behind scalar library APIs. Public
shared/weak library signatures, C/C++ foreign handle ABI, retained Go emission
and the freestanding profile are not supported.
