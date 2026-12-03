# Nested source namespaces

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

Named namespace blocks can nest. Dotted declarations reopen the same scope:

```ts
namespace Geometry {
  function offset(value: int64): int64 {
    return value + 2;
  }

  namespace Point {
    function coordinate(value: int64): int64 {
      return offset(value);
    }
  }
}

namespace Geometry.Point {
  function answer(): int64 {
    return coordinate(40);
  }
}

function result(): int64 {
  return Geometry.Point.answer();
}
```

The [runnable example](../examples/nested-namespaces/main.kirsrc) returns `42`.
Nested and dotted declarations use the same private function identities and
overload families, independent of declaration order. A dotted declaration
creates intermediate scopes when they do not yet exist.
[Module-level aliases](cpp-namespace-aliases.md) can shorten these paths and
chain through other aliases; declarations inside namespace blocks remain outside
the alias profile.
[Scoped types and constants](cpp-namespace-data.md) extend the same lookup and
reopening rules to aliases, compile-time values and dependent array extents.

## Name lookup

Unqualified function lookup searches the containing namespace and then its
parents, selecting the nearest declaration before root/import fallback. Local
values, parameters and captured arrows retain ordinary lexical shadowing.
Default callbacks and lifted arrows retain the declaration context. A namespace
member function also takes precedence over an outer constant, type conversion
or builtin expression spelling. Constant array extents retain this context and
reject runtime function calls rather than folding a same-spelled outer value.

Qualified child and sibling paths resolve relative to the nearest enclosing
scope before global roots. Inside `Geometry.Point`, `Point.coordinate` can name
the same scope and `Other.run` can name a sibling `Geometry.Other`. Root paths
such as `Geometry.Point.coordinate` resolve when their first component is not
hidden by a nearer namespace. Absolute global namespace qualification is not
part of this profile. Explicit qualified
namespace lookup takes precedence over a function with the same spelling.

Qualified child interfaces contain only declarations in that child or its
descendants: `Geometry.Point.offset` rejects when `offset` is declared only in
`Geometry`, even though an unqualified call inside Point can find it. A nearer
child namespace hides an outer function with that name; it cannot be called as
a runtime value. Functions and child namespaces cannot share a name in the same
scope, regardless of declaration order. Names of visible namespace roots cannot
be shadowed by local values, parameters or type parameters in this profile.

## Representation, limits and boundaries

Declaration expansion uses an explicit scope stack. Qualified interfaces and
lexical lookup are prepared separately; functions lower to existing typed KIR
calls. There is no runtime namespace object, dictionary, allocation or reference
count. Existing automatic owner replacement/destruction, borrowing, generics,
callbacks and the scalar freestanding profile retain their contracts.

Scopes are private to a source module. Root exported functions remain the
boundary for source imports and public C++/selected C ABI clients. This does not
publish a literal matching native C++ namespace ABI or merge scopes across
source files.

Limits are **16 namespace components**, **256 bytes per complete namespace
path**, **64 distinct scopes**, **256 declaration blocks** and **4,096 member
declarations** per source parse. Intermediate dotted scopes count toward the
scope limit. Member names retain the existing 256-byte bound. Invalid or
over-limit input returns a normal compiler diagnostic.

Namespace-local classes/imports, recursive namespace alias views, `using`,
anonymous/inline namespaces, namespace exports and extension methods remain
separate work. This is static source organization, not TypeScript runtime
namespace compatibility.

Parsing/identity allocation remain in `namespace_declarations.cpp`;
`namespace_lookup.cpp` owns ancestor/relative scope selection. Parser hooks
preserve expression/extent context, and module binding reuses lexical capture
traversal. See [executed verification](verification/nested-namespaces.md).
