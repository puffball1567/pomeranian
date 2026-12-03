# Namespace-local aliases

A named namespace can declare an alias to another namespace:

```ts
namespace Geometry {
  type Point = { x: int64; y: int64 };
  const Origin: Point = { x: 20, y: 22 };
  function total(point: Point = Origin): int64 {
    return point.x + point.y;
  }
}

namespace Drawing {
  namespace Shapes = Geometry;
  function total(point: Shapes.Point = Shapes.Origin): int64 {
    return Shapes.total(point);
  }
}

function result(): int64 {
  return Drawing.total();
}
```

The [public CLI example](../examples/scoped-namespace-aliases/main.kirsrc)
returns `42`. `Drawing.Shapes.total()` also resolves directly. A root alias of
`Drawing` exposes the same nested alias members.

## Lookup and composition

Alias targets resolve in their declaration scope, then enclosing namespaces,
then the module root. A nearer namespace or alias takes precedence. A nearer
ordinary type, constant or function blocks fallback to a same-spelled outer
namespace. Qualified child lookup retains the existing rule that parent-only
members are not inherited into the child's explicit interface.

Declarations may appear in any order, including forward alias chains and
aliases declared in a later reopening of a namespace. Qualified targets may
traverse several aliases. Imported source namespaces, type-only imports and
visible imported subtrees use the existing module visibility rules. Separate
source modules retain independent same-spelled aliases.

Aliases expose original type, constant and function identities. Annotations,
conversions, declaration-scoped array extents, defaults, generic specialization,
exact overload groups and callback references use ordinary resolution. Inferred
borrows, owner replacement and automatic destruction retain the original
function contracts. Alias syntax adds no runtime namespace object, wrapper,
reference count or allocation. Replacing aliases with their fully qualified
original targets produces identical canonical KIR for the reference workload.

Root wrappers may export supported type/constant/function APIs using a scoped
alias. This does not export the alias declaration itself or introduce a literal
native C++ namespace/type ABI.

## Bounds and diagnostics

Root and namespace-local aliases share a budget of **64 declarations** per
source module. Existing namespace depth/block/member budgets still apply.
Alias names and qualified declaration paths are limited to **256 bytes**;
written target paths have at most **32 components**. Resolved target paths are
also limited to **256 bytes**.

The **8,192 member-binding** budget covers materialized alias views and new
qualified bindings published into containing namespace views. Both target-chain
resolution and member-view dependency resolution use bounded iterative work
lists instead of recursive alias expansion.

Duplicate declarations, collisions with namespaces/members/imports, unknown or
non-namespace targets, alias cycles and recursive namespace member views reject
with compiler diagnostics before native execution. For example, the current
finite-view profile rejects:

```ts
namespace Tree {
  namespace Again = Tree;
}
```

C++ permits this recursive namespace alias. General recursive member views are
not supported by the current flattened source namespace representation. The
compiler diagnoses the dependency cycle instead of expanding indefinitely.

Aliases cannot be reopened with new declarations, exported directly, used as
runtime values or shadowed by function parameters/local values in their visible
scope. Function-local alias declarations, namespace-local imports/classes and
`using` declarations remain separate work.

## Implementation boundaries

`namespace_aliases.cpp` parses the bounded alias spelling and collects root
aliases. `namespace_declarations.cpp` collects qualified local declarations.
`namespace_alias_binding.cpp` resolves lexical target dependencies and finite
member views, checks collisions and publishes qualified ancestor bindings.
Existing type/parser/binding stages consume those views without adding alias
nodes to typed KIR.

See [executed verification](verification/scoped-namespace-aliases.md).
