# Module-level rest arrows

A module `const` arrow can collect trailing arguments into an independently
owned `Array<T>`. Concrete and generic declarations use the same packing and
default-argument checks as ordinary rest functions.

```ts
const gather = <T = string>(...values: Array<T>): Array<T> => values

const prefix = <T>(
  head: T, copy: T = head, ...tail: Array<T>
): Array<T> => [head, copy, ...tail]

function collectInput(input: Array<int64>): Array<int64> {
  const collect = gather<int64>
  const values = collect(int64(7), ...input, int64(8), ...[])
  const copiedHead = prefix(int64(7))
  return values
}
```

Both expression and block bodies work. The final parameter must be a named
`Array<T>` with no default. A defaulted fixed suffix can precede it; omitting
that suffix evaluates its defaults in declaration order and supplies an empty
rest array. A spread supplies rest elements and cannot fill or skip fixed slots.
Each call accepts at most 64 rest segments under the existing packing limit.
Type defaults or fixed arguments can establish `T` for an empty pack. An
untyped empty literal spread supplies no type evidence. A
[typed fixed-array spread](cpp-fixed-rest.md), including a typed zero-length
array, supplies its exact element type.

## References and modules

An inferred immutable binding retains the defining declaration and resolved
generic arguments. Aliases, parenthesized calls, permitted nested immutable
captures and void optional calls keep the same packing/default adapters:

```ts
function collectAgain(input: Array<int64>): Array<int64> {
  const saved = gather<int64>
  const alias = saved
  const values = (alias)(int64(1), ...input)
  alias?.(int64(2), ...input)
  return values
}
```

Named/default/namespace source imports and reexports preserve the declaration.
An anonymous default arrow can also have rest parameters:

```ts
export default <T = string>(...values: Array<T>): Array<T> => values
```

The compiler distinguishes module arrow declarations from lifted local
lambdas. [Scope-bound local rest arrows](cpp-local-rest.md) can use checked
immutable captures. A new generic list on a local arrow, mutable or
escaping rest references, plain `Array` function-pointer annotations and arrow
overload groups remain excluded. Existing constraints and recursive ownership
checks apply even to unused declarations and empty packs.

## Values and native interfaces

Values and spreads evaluate exactly once from left to right. Packs own their
storage, including nested permitted values and byte strings; later changes to
the result or rest parameter do not modify the caller's input array. The Go
reference explicitly copies slices to model this independent ownership.

The frontend normalizes rest/spread calls into existing fixed KIR calls and
owning-array construction. Module arrow identity is frontend metadata and does
not change the KIR schema. No native ellipsis, new callable allocation,
reference counter or manual memory operation is added. This does not make
arrows eligible for ordinary named-function overload groups.

Rest helpers can remain private behind concrete scalar C++/C export wrappers.
A public native rest signature or unresolved native template stays rejected.
Packs retain the hosted allocation policy, including empty packs; the strict
freestanding profile does not gain an allocator or bounded storage guarantee.

The [executable example](../examples/module-rest-arrows.kirsrc) returns 42.
See the [verification report](verification/rest-arrows.md) for complete-value
Go comparisons, source failures and compiler/runtime memory results.
