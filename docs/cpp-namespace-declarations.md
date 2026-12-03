# Source namespace declarations

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

Top-level `namespace` blocks group ordinary named functions under static
qualified lookup:

```ts
namespace Arithmetic {
  function add(left: int64, right: int64): int64 {
    return left + right;
  }
}

namespace Arithmetic {
  function answer(): int64 {
    return add(20, 22);
  }
}

function result(): int64 {
  return Arithmetic.answer();
}
```

The [runnable example](../examples/source-namespaces/main.kirsrc) returns `42`.
A block can be reopened in the same source module.
[Nested scopes and dotted declarations](cpp-nested-namespaces.md) extend this
profile with ancestor function lookup and relative child/sibling paths.
Members with the same name
form the existing exact type/arity overload family. Other namespaces and source
modules retain independent members with the same spelling.
[Static namespace aliases](cpp-namespace-aliases.md) give existing scopes and
visible imported subtrees shorter names without changing their identities.
[Namespace types and constants](cpp-namespace-data.md) extend this with scoped
type aliases, compile-time values and context-aware dependency resolution.

## Lookup and lexical scope

`Arithmetic.add` selects a statically known function. Inside an Arithmetic
function, unqualified `add` first selects that namespace's member. Missing local
members retain ordinary root/import lookup. Fully qualified cross-namespace
calls work regardless of declaration order. Local values, function parameters
and captured arrows preserve lexical shadowing. A function named like its
namespace does not prevent explicit namespace qualification.

Value lookup prefers a namespace function over an outer type's conversion
spelling, an outer constant or a builtin expression spelling. Type annotations
continue using the existing type environment. Constant array-length evaluation
carries the namespace context: a runtime function cannot silently become an
outer constant or type cast, nor be evaluated as a shadowed builtin.

Namespace roots follow existing module-namespace binding rules: root function,
type, import, parameter or local declarations cannot shadow them. Unknown members,
computed member access and using a namespace as a runtime value reject.

## Function and lifetime behavior

Existing function profiles compose: generics, exact overloads, default arguments,
callbacks, immutable local captures, root type aliases, arrays, records and
bounded ordinary recursion. Resource-bearing functions keep existing inferred
borrow/consume behavior and automatic owner cleanup/replacement. Namespacing
does not make an otherwise invalid function signature or lifetime valid.

The frontend assigns collision-free private function identities and binds the
parsed references with existing lexical/capture traversal. Lifted arrows retain
their declaration context until binding. Namespace markers/context are removed
before KIR emission; KIR contains ordinary typed functions, calls and values.
There is no runtime namespace object, lookup dictionary, new allocator or
reference count. The native optimizer receives the existing function/call forms.

Scalar-only namespaces also work in the existing nonallocating freestanding
profile. Its target, stack, call-depth and execution-time limits remain the
ordinary profile's separate contracts; a namespace does not establish WCET.

## Source modules and public boundaries

Each source module owns its declarations. The same namespace/member names in
several modules remain distinct after module binding. Existing `import * as`
views can import root exported wrappers that call private namespace functions.
The implementation does not merge declaration scopes across source files.

Namespace members use ordinary function, type-alias and typed constant declarations and are visible
through qualified names within their source module. `export namespace` and
`export` inside namespace blocks reject. Publish ordinary root functions when
an API must cross source modules or the native C++/selected C ABI boundary.
The generated public headers expose those wrappers, not private namespace
implementation names. This initial slice preserves static source lookup; it
does not publish a literal matching C++ namespace ABI.

## Accepted declaration profile

Named namespaces contain named functions, type aliases, typed constants and nested namespace declarations.
Empty blocks and an optional semicolon after a block are accepted.
Complete namespace paths and member names are limited to 256 bytes each to bound
repeated compiler metadata. Namespace paths have at most 16 components. Other
limits are 64 distinct scopes, 256 declaration blocks and 4,096 member
declarations per source parse, with existing input/function limits also applied.
Exceeding a bound produces a normal compiler diagnostic.

Anonymous/inline namespaces, namespace-local classes or
imports, `using` declarations, recursive namespace alias views, namespace exports/objects, extension
methods and direct public native namespace ABI remain separate work. The
namespace syntax is static language organization, not TypeScript runtime
namespace compatibility.

Parsing/balancing/name allocation live in
`frontend/cpp/namespace_declarations.cpp`. Parser hooks retain expression/extent
context; `source_module_bindings.cpp` reuses lexical capture/reference binding.
The backend does not depend on the new source spelling. See
[executed verification](verification/namespace-declarations.md).
