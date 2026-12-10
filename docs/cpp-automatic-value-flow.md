# Conditional and deferred automatic values

Automatic value storage composes with lazy Map conditionals and lexical
scope-exit snapshots. Both operations preserve the existing independent value
semantics; neither exposes a reference into a container.
The [executable example](../examples/automatic-value-flow.kirsrc) returns 42
after independently updating a selected Map and registering generic cleanup.

## Choosing a Map

```ts
function choose<T extends comparable>(
  flag: boolean, left: Map<string, T>, right: Map<string, T>
): Map<string, T> {
  return flag ? left : right
}
```

The condition runs once and exactly one branch runs. Both branches must have
the same checked type. Changing the result leaves the original Maps unchanged,
including recursively owned arrays, records and Maps. This adds no ordering or
equality relation for Maps. Unsupported capability-bearing shapes and generic
leaves without copy proofs still reject.

## Retaining a snapshot

`defer` may retain supported Maps, arrays/records containing Maps and nullable
capture-free function values, including functions returning Maps or complex
values. Complex scalars and their fixed-array/record/value-class containers
can also be retained. Stored
function values retain their target; absence remains null and can use the
ordinary null-coalescing fallback. These values are arguments to a statically
known nonthrowing direct cleanup function. An indirect cleanup call such as
`defer callback()` remains unsupported.

```ts
function inspect<T extends comparable>(
  table: Map<string, T>, visit: (value: T) => void
): void {
  for (const value of mapValues(table)) {
    visit(value)
  }
}

function retain<T extends comparable>(
  table: Map<string, T>, visit: (value: T) => void
): void {
  defer inspect<T>(table, visit)
}
```

Every symbolic leaf needs a universal copy proof in its enclosing generic
function. A bounded generic caller can register snapshots without waiting for
a concrete instantiation. An unbounded parameter still rejects, even when
current callers use integers or strings. Concrete generic cleanup callees may
keep their existing broader declaration bounds: the registration site checks
the actual retained shape independently. Discarding a generic call result
also honors these copy bounds, including comparable and ordered parameters;
an unconstrained result does not establish a safe value copy.

Explicit arguments evaluate once, from left to right, at registration. Guards
retain independent container copies and function targets. Later source
assignments cannot change them. Cleanup runs in reverse registration order on
lexical scope exit, return, loop jumps and handled source-error unwinding.
Return operands evaluate before the enclosing guards run. Omitted defaults
retain ordinary callee-entry semantics.

## Boundaries and cost

Snapshots share the recursive value-storage depth budget. Owning resources,
borrowed references, shared/task/channel capabilities and their hidden
callable forms remain excluded. Escaping bound closures,
throwing cleanup, consuming/mutable-borrow cleanup parameters and block-form
deferred code are not enabled. The strict freestanding profile still rejects
defer and hosted Map storage.

Existing C++ conditional expressions and inline noncopyable guards implement
these operations. No trusted KIR operation, separate guard allocation or
user-managed lifetime was added. Container snapshots can allocate and copy;
this does not establish allocation-free execution or a worst-case time bound.
See the [scope-exit policy](cpp-deferred-calls.md) and
[verification record](koichiro-compiler-verification.md) for costs, tested paths
and sanitizer exclusions.
