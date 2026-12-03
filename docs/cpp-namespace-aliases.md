# Static namespace aliases

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

A module-level alias gives an existing namespace a shorter name:

```ts
namespace Point = Geometry.Point;

namespace Geometry.Point {
  function coordinate(value: int64): int64 {
    return value + 2;
  }
}

function result(): int64 {
  return Point.coordinate(40);
}
```

The [runnable example](../examples/namespace-aliases/main.kirsrc) returns `42`.
Alias declarations may precede their targets and form acyclic chains. A dotted
target can pass through another alias: `namespace Root = Geometry; namespace
Point = Root.Point;`. Root aliases are also visible inside nested functions.
Aliases can appear at module scope or inside named namespace blocks;
function-local aliases remain unsupported. The left-hand side is one identifier.

## Imports, values and types

Aliases preserve the target's existing static interface:

```ts
import * as Package from "./api.kirsrc";
namespace Numbers = Package.Numbers;

type Count = Numbers.Count;
const Bias: Count = Numbers.Bias;

function addBias(value: Count): Count {
  return Numbers.inc(value);
}
```

Here `Package.Numbers` must be a visible namespace subtree exported by that
module. Its original visibility remains in force. An alias of a type-only import
exposes only that import's types; it cannot recover values removed by filtering.
An alias cannot expose private source declarations or turn an individual
function, type or constant into a namespace. An exact known empty namespace is
also a valid target; a virtual imported subtree must have visible descendants.
[Namespace-local types and constants](cpp-namespace-data.md) are also visible
through an alias using the same private bindings.

Functions retain exact overload families, generic specialization, defaults,
callbacks, captures and automatic owner cleanup. Types and constants refer to
the same imported bindings. Aliases refer to the original function identities;
they do not add functions, clone runtime state or insert dynamic lookup.
Generated KIR is identical to using the full original paths in the tested profile.

Alias names are reserved during private identity allocation, including unused
aliases that resemble an internal generated name. Such spellings do not make
an otherwise-valid source program collide with compiler-generated functions.

## Binding and limits

Alias chains resolve iteratively. Self/indirect cycles, unknown targets,
duplicate aliases and declaration/import collisions reject with ordinary
diagnostics. Aliases cannot be reopened with namespace blocks or extended by
new alias-local declarations. Visible alias names follow existing namespace
shadowing rules for functions, types, values, parameters and type parameters.
Aliases are static qualifiers, not runtime values or computed objects.

Each source parse accepts at most **64 alias declarations**, **256 bytes per
alias name or target path**, **32 target path components**, and **8,192 alias
member bindings in total**. Copying the same visible interface through several
aliases counts each published view against the metadata budget. Scoped aliases
also count new qualified ancestor bindings, as described in the scoped profile. Existing
namespace/member and module-import limits still apply. No runtime capacity or
execution-time guarantee follows from compiler metadata limits.

Aliases are private to each source module. Export ordinary root wrapper
functions when crossing source modules or public C++/selected C ABI boundaries.
Alias exports, recursive member views, alias reopening, `using`
declarations and a public native namespace-alias ABI remain separate work.
This syntax is not TypeScript's import-equals compatibility mode.

`namespace_aliases.cpp` owns alias parsing/root collection;
`namespace_alias_binding.cpp` owns iterative dependency resolution and
namespace view binding. The parser applies the views before ordinary
type/constant/function resolution; KIR and backend schemas are unchanged.
See [executed verification](verification/namespace-aliases.md).
