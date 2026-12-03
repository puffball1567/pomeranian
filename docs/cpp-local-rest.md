# Scope-bound local rest arrows

Local arrows can collect typed rest arguments, either through an immediate
invocation or an inferred immutable binding. They may use the existing checked
immutable capture environment:

```ts
function result(): int64 {
  const base: int64 = 20
  const add = (head: int64 = base, ...tail: Array<int64>): int64 => {
    let total = head
    for (const value of tail) { total += value }
    return total
  }
  const alias = add
  alias?.(base, ...[int64(22)])
  return alias(base, ...[int64(22)])
}
```

The [executable example](../examples/local-rest-arrows.kirsrc) also checks the
omitted default and returns 42 through the source CLI.

## Calls and defaults

Capture-free and captured local arrows use ordinary typed rest packing. Empty
packs, values mixed with Array spreads, fixed arguments, inferred aliases,
parenthesized calls and void optional calls retain their source declaration.
[Fixed-array rest spreads](cpp-fixed-rest.md) supply their exact element type
for inference, including typed zero-length arrays.
An immediate optional call to a local rest arrow also preserves its fixed ABI
and evaluates its operands once.

Hidden capture arguments precede user-visible parameters. Default-adapter
selection counts only the user-visible supplied arguments. For example, an
arrow with two captures and one omitted fixed head selects its zero-visible-
argument adapter. Its capture environment is retained before evaluating that
head's default. Supplied fixed slots skip their defaults. A spread supplies
rest values and cannot fill or skip fixed slots.

Local arrows inside generic declarations inherit lexical type arguments and
constraints, including parameters used only by a body or default. All symbolic
arguments still require the existing recursive copy-value proof, even for a
capture-free immediate invocation. A new generic parameter list on a local
arrow remains unsupported.

## Scope and ownership

Capture bindings must already be initialized and immutable. Ordinary function
arguments can first be saved in `const` bindings before being captured. Saved
aliases retain resolved symbols, so a later binding with the same spelling does
not redirect an earlier capture. Nested immutable callables can capture a saved
rest target together with its existing environment.

Rest packs own their storage. Modifying a pack or returned array does not alter
an earlier input or capture. No closure object, garbage collector, reference
counter or manual release operation is added; string/array value copies retain
their existing allocation behavior and RAII cleanup.

Direct mutable/resource captures, writes through ordinary value captures, returning or storing rest
callables in general runtime values, mutable rest aliases, explicit plain
Array-parameter function types and direct use as variadic collection callbacks
remain rejected. Collection algorithms can instead use an ordinary fixed-arity
wrapper that invokes a saved rest helper with explicit spreads. Public native
interfaces use concrete wrappers, and rest packs retain the hosted profile;
empty packs do not enable strict freestanding allocation.

[Retained owning method identities](cpp-borrowed-owner-captures.md) can also be
captured by nonescaping local rest arrows through NoConsume receiver slots.
That profile supports checked receiver mutation and repeated local invocation;
its borrowed environments cannot yet cross an array-callback boundary.

The KIR schema and backend emitters are unchanged. Captures and packed arguments
become ordinary private function parameters and owning-array values. See the
[verification report](verification/local-rest.md) for independent Go comparisons,
rejection checks and compiler/runtime memory results.
