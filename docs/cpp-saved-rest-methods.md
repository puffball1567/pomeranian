# Saved rest methods

A single instance or extension method with a rest parameter can be retained in
an inferred `const` binding. Saving the method evaluates its receiver once and
retains an independent value snapshot. Later calls use the original source
declaration's rest syntax and defaults.

```ts
function plus(this: int64, step: int64 = 2, ...values: Array<int64>): int64 {
  let total = this + step
  for (const value of values) { total += value }
  return total
}

function result(): int64 {
  let original: int64 = 30
  const saved = original.plus
  const alias = saved
  original = 0
  alias?.()
  return (alias)(5, ...[3, 4])
}
```

The [runnable example](../examples/saved-rest-methods.kirsrc) returns 42.
The optional call discards its result and releases its temporary values.
Ordinary calls return the declared result. A saved reference is nonnull;
optional syntax does not change its identity or parameter rules.

## Calls and snapshots

Const aliases and permitted immutable nested captures retain the selected
declaration, concrete generic arguments and frozen receiver. Scalar, string,
array and supported class values follow ordinary value-copy semantics and
automatic cleanup. Mutating the original receiver after saving the method
does not alter the snapshot. Fields and getters keep precedence over extension
methods with the same source name.

Generic parameters are resolved when saving the method, using the receiver,
explicit type arguments and declared type defaults. Calls do not introduce
fresh generic specializations; an already saved local does not accept a new
type-argument list. The existing constraint and ownership checks still apply.

Arguments evaluate once in source order. Fully supplied fixed arguments skip
their defaults. Omitting an eligible trailing fixed suffix runs its defaults
inside the defining declaration's adapter and provides an empty rest array.
Spreads cannot fill fixed slots. Named/default imports and re-exports preserve
the defining module's private helpers, independently of caller names.

## Boundaries

These are retained source identities for local invocation, rather than general
rest function pointers. Do not annotate a saved rest method with a plain
fixed-function type such as `(xs: Array<int64>) => int64`: an array parameter
and a rest parameter have different call syntax. Use an inferred `const`.
Ordinary annotated fixed candidates in mixed overload groups remain supported;
rest overload-group references do not acquire a selection rule.

Mutable callable bindings, returning or storing these references in collections,
general callback passing and escaping captures remain rejected. General rest function pointers, generic overload groups and broader ownership or
lifetime signatures remain separate work. Ordinary concrete wrappers can call
saved methods and publish fixed C++ or C ABI interfaces.

Collection callbacks also require a fixed function shape. Use an explicit
adapter such as `(items: Array<int64>): Array<int64> => saved(...items)` when
mapping an array of arrays. Passing `saved` directly to `map` is rejected,
including through aliases, so a plain Array parameter cannot silently become
a packed rest parameter.

Rest packs use owning `Array<T>` storage and may allocate. The existing limit
of 64 rest argument segments applies, with each spread counting as one segment.
This does not add freestanding rest allocation, native ellipsis, a KIR opcode,
runtime callable allocation or user-managed memory.

See [module extensions](cpp-module-extensions.md),
[source rest methods](cpp-rest-methods.md) and
[compiler verification](koichiro-compiler-verification.md).

[Saved ordinary/static rest functions](cpp-saved-rest-functions.md) retain
source identities without a receiver or runtime callable allocation.
