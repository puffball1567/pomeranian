# Direct checked observations of bounded owners

`boxHas` and `boxReadChecked` accept a whole BoundedBox variable, a `tryBox`
constructor, an owner-returning factory or a supported owner-valued selection.
The result is an independent boolean or `{ok, value}` snapshot. No reference
escapes, and no wrapper function or manual release is required.

```ts
function result(): int64 {
  const ready = boxHas(tryBox(1))
  const answer = ready ? boxReadChecked(tryBox(42)) : { ok: false, value: 0 }
  return answer.value
}
```

With `-box-slots 1`, the [example](../examples/bounded-observations.kirsrc)
returns 42. The first temporary is destroyed at the end of its statement, so
the next allocation can reuse that slot. Capacity zero produces a normal false
presence/zero payload result. All nine existing payload types remain supported:
boolean, signed/unsigned 8/16/32/64-bit integers, `float32` and `float64`.

## Whole-owner selection and borrowing

```ts
function choose(flag: boolean, left: BoundedBox<int64>, right: BoundedBox<int64>): {ok: boolean, value: int64} {
  return boxReadChecked(flag ? left : right)
}
```

The [owner-valued selection rules](cpp-owner-selection.md) still apply. Selecting
whole variables transfers the chosen handle into a temporary; its observation
does not turn the transfer into a borrow of the original. Every possibly moved
source becomes unavailable until reinitialization. Selecting the same source
twice transfers it once, and inferred consumption reaches selecting parameters.
Passing both parameters to `choose` transfers both to the callee, which destroys
its unreturned owner before returning the independent checked result.

Reading an existing variable directly remains a read borrow and leaves the
owner available. A borrowed parameter cannot be selected into a new owner.
Mutable updates still require a stable writable variable. Temporary or selected
receivers for `boxWriteChecked`, const mutation, moved-source reads, partial
field moves and conflicting aliases remain rejected. This extension creates no
new references, owner containers, generic owner specialization or public owner
ABI. Checked results can use their existing copyable array/record/call surfaces.

## Evaluation order and temporary lifetime

Multiple checked observations used as ordinary value-call arguments are staged
left to right in separate full expressions. Only their independent result values
are staged; the move-only receiver is never copied. Ordinary arithmetic with
these stateful operands uses the same existing ordered value staging.

```ts
type Checked = { ok: boolean, value: int64 }

function pair(first: Checked, second: Checked): [2]boolean {
  return [first.ok, second.ok]
}

// Both succeed with one slot: each observation temporary is destroyed
// before the next staged argument begins.
const flags = pair(boxReadChecked(tryBox(1)), boxReadChecked(tryBox(2)))
```

Native short-circuit chains retain full-expression temporary lifetime. With
one slot, the second reached allocation below fails normally because the first
temporary still owns the slot until the expression ends:

```ts
const both = boxHas(tryBox(1)) && boxHas(tryBox(2))
```

The second boolean still has a well-defined checked result; there is no
trap or user cleanup obligation. Separate statements can reuse the slot after
that expression. Box-bearing `?:` lowers through structured `if/else` paths:
the guard's full expression ends before its selected branch begins. Callback
invocation and consuming-callee cleanup retain their normal function scopes.
These are explicit lifetime contracts, not a claim that every syntax form has
an identical allocation lifetime or that Go GC timing models bounded pools.

Array literals containing temporary bounded owners stage each element's
independent value in a separate full expression, then move those values into
the final array. With one slot, both observations below therefore succeed:

```ts
const values: [2]Checked = [boxReadChecked(tryBox(1)), boxReadChecked(tryBox(2))]
```

This explicit lowering avoids compiler-dependent destruction timing observed
for direct nested C++ aggregate expressions. Ordinary array literals without
temporary bounded owners retain their existing construction path. No owner is
copied or stored in the array.

## Implementation and limits

The [frontend checker](../frontend/cpp/bounded_boxes.cpp) admits read-only
temporary receivers while retaining variable-only writes. The
[KIR operation validator](../kir/bounded_boxes.go) restricts observations to
supported whole-owner forms; ordinary expression/call validation checks their
complete typed trees. [Lazy argument admission](../kir/lazy_owner_arguments.go)
and [ordered value staging](../kir/foreign_effects.go) reuse existing
ownership validation and emission. Native receiver parentheses preserve
expression grouping. [Array snapshots](../kir/bounded_observation_arrays.go)
make temporary cleanup explicit before the next element.

There is no new pool, heap allocation, reference count or runtime ownership join
introduced by observation. Constructors and factories retain their existing
costs. Capacity metadata is still mandatory and bounds only the optional scalar
pool. Ordinary Box/string/container storage and total stack/heap/time remain
separate. The strict freestanding source profile still rejects this hosted
resource surface.

## Verification

[Source-to-native comparisons](../internal/cppfrontendtest/bounded_observations_test.go)
exercise direct factories, selected owners, scalar observations, callbacks,
ordered calls/arithmetic, braced arrays, source modules and separate C++/C ABI
clients. Handwritten Go references model capacities explicitly and compare all
result fields and factory traces. The native harness also counts occupied slots
after each returned evaluation. KIR tests cover all payload types, canonical
transport, moved/borrowed states, malformed operations and ordered snapshots.
Executed modes and exclusions are recorded in
[the verification report](verification/bounded-observations.md).
