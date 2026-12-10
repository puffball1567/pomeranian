# Saved ordinary and static rest functions

A single ordinary or static source function with a rest parameter can be saved
in an inferred immutable local binding. Calls retain its source declaration's
rest syntax, generic specialization and definition-site defaults.

```ts
function sum(head: int64 = 30, ...values: Array<int64>): int64 {
  let total = head
  for (const value of values) { total += value }
  return total
}

function result(): int64 {
  const saved = sum
  const alias = saved
  alias?.()
  return (alias)(30, 5, ...[7])
}
```

The [runnable example](../examples/saved-rest-functions.kirsrc) returns 42 and
also saves a static method as `const member = Math.sum`. Class aliases and
literal keys such as `Math["sum"]` retain the existing static lookup rules.
A runtime variable that shadows a class qualifier cannot be bypassed by saving
its member. Getter-produced pointers keep their ordinary fixed-arity rules;
saving a getter result does not turn it into a rest declaration.

## Identity and specialization

Const aliases and permitted immutable nested captures retain the selected
declaration. Ordinary calls, parenthesized calls and void optional calls use
the existing rest checker and default adapters. Supplied operands run once in
source order. Omitted trailing fixed defaults run in declaration order after
supplied operands and provide an empty rest array. Spreads cannot fill or skip
fixed slots. Optional calls discard their results with automatic cleanup.

Named, default and namespace imports, forwarding exports and star diamonds
retain the defining identity. Caller aliases or same-named helpers cannot
retarget private defaults. Separate modules with the same function spelling
remain separate declarations.

Generic arguments are resolved when saving the function. For example,
`const collect = Gather<int64>` fixes the element type for later calls. Declared
type defaults and dependent defaults apply. A generic parameter with neither
an explicit type nor a declared default is rejected; later call arguments do
not specialize an already saved local. Saved aliases do not accept new type
arguments. Existing constraint and function-value ownership checks still apply.

## Boundaries

Saved source identities are distinct from general function pointers. A plain
`(xs: Array<int64>) => int64` annotation describes one Array argument, not a
rest parameter, and is rejected for these bindings. Use inferred `const`
bindings. Annotations can still select fixed candidates from mixed overload
groups; rest overload-group references do not acquire a selection rule.

Mutable callable storage, returning these references, storing them in records
or collections and passing them as general callbacks remain rejected. Direct
collection-callback use such as `map(rows, saved)` is also rejected. An explicit
adapter such as `(items: Array<int64>): Array<int64> => saved(...items)` retains
ordinary source semantics and works with supported synchronous algorithms.

Global saved bindings, general rest function types, generic overload groups
and broader ownership/lifetime signatures remain separate work. Concrete
ordinary entry wrappers can call saved functions and publish fixed C++ or
C ABI interfaces. Native ellipsis and public native rest signatures are not
introduced.

Rest packs retain owning `Array<T>` storage and may allocate. The 64-rest-segment
limit still applies, with a spread counting as one segment. Saving a function
does not enable the nonallocating freestanding profile. It creates no receiver,
runtime environment allocation, runtime dispatch dictionary, KIR opcode or
manual memory operation.

See [saved instance/extension methods](cpp-saved-rest-methods.md),
[module exports](cpp-module-reexports.md) and
[compiler verification](koichiro-compiler-verification.md).
