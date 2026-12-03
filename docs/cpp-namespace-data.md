# Namespace types and constants

[Namespace-local aliases](cpp-scoped-namespace-aliases.md) extend root aliases
with lexical targets, scoped alias chains and qualified ancestor views.

Namespaces can group transparent type aliases, explicitly typed compile-time
constants and named functions:

```ts
namespace Geometry {
  type Coordinate = int64;
  type Point = { x: Coordinate; y: Coordinate };
  const Origin: Point = { x: 20, y: 22 };

  function total(point: Point = Origin): Coordinate {
    return point.x + point.y;
  }
}

namespace Drawing = Geometry;

function result(): int64 {
  return Drawing.total();
}
```

The [runnable example](../examples/namespace-data/main.kirsrc) returns `42`.
Qualified names work in annotations, conversions, generic arguments and value
expressions. Existing namespace aliases expose the same type/value bindings.

## Scope and dependencies

Declarations can be reordered and namespaces can be reopened. Unqualified names
resolve in the declaration's namespace and then its parents before module-root
fallback. A nearer type, constant or function masks an outer member of the same
name. Explicit qualified child lookup does not inherit parent-only members.
Fields and record keys retain their original spellings independently of type or
constant names.
An inner child namespace cannot be used as a type by falling back to a
same-spelled outer type. Conversely, an unqualified namespace-local type keeps
its type meaning when a global namespace has the same spelling; explicit
dotted namespace qualification retains the ordinary namespace lookup rules.

Types and values share the existing iterative dependency resolver. For example,
`type Row = [Width]Word`, `const Width: int64 = 2` and `type Word = uint64` may
appear in any order. The array length resolves in the alias's declaration scope;
it does not accidentally use a same-spelled outer constant or builtin. Pure
type cycles, pure value cycles and mixed type/array-length/value cycles reject
with ordinary compiler diagnostics.

Functions, defaults and captured arrows retain their declaration scope. Local
value bindings/parameters preserve lexical shadowing. Local type aliases retain
their canonical local types, including when a nested array-extent parser is
created. Existing generic-function constraints and exact overload rules remain
in force.
Array extents retain the existing compile-time-only environment; runtime local
values do not become type dependencies.

## Constant and lifetime profile

Constants reuse the module's existing explicitly typed compile-time value rules.
Supported fixed-value shapes include integers, booleans, byte strings, fixed
arrays and comparable records as permitted by ordinary constant evaluation.
No mutable namespace variables, runtime constant initialization, callable
constant values or resource-bearing constant allocations are introduced.

Namespace type aliases can describe supported owning types, including owning
records. Functions using those aliases retain inferred borrowing/consumption,
automatic owner replacement and cleanup. A type alias does not allocate or
extend a value's lifetime. Manual release and user lifetime annotations are not
required for these ordinary values.

Namespace organization adds no runtime namespace object, lookup table, mutable
global storage or reference count. The frontend resolves aliases/constants and
removes declaration-context metadata before KIR serialization. Scalar-only
declarations retain the existing nonallocating freestanding profile; this is
separate from target, stack-depth and WCET contracts.

## Boundaries and diagnostics

Scopes remain private to each source module. Existing root export rules can
publish type/value aliases or wrapper functions that reference namespace
members. Separate source modules retain independent same-spelled declarations.
The tested native boundary uses ordinary public scalar C++/selected C ABI
wrappers; it does not publish a literal matching C++ namespace/type/global ABI.

Same-scope type/constant duplicates and type/value/function name conflicts
reject. A child namespace cannot share a same-scope member name. Function
overloads remain the existing exception for same-named declarations. Missing
members, invalid types/initializers, dependency cycles, inferred namespace
constants, mutable variables and member exports reject before native execution.

The existing namespace limits apply: 16 scope components, 256 bytes per path or
member name, 64 distinct scopes and 256 declaration blocks. The 4,096 member
declaration budget now covers functions, type aliases and typed constants
together. Existing type/value expansion and module-input budgets also apply.

Namespace-local classes/imports, recursive namespace alias views, generic type-alias declarations,
`using`, namespace exports and literal public native namespace ABI remain
separate work.

`namespace_data_tokens.cpp` bounds type/constant declaration collection.
`namespace_declarations.cpp` allocates private member identities and records
type/value declaration contexts. `namespace_lookup.cpp`, `type_aliases.cpp`
and `module_resolution.cpp` handle context-aware dependency lookup/materialization.
Parser/binding hooks preserve lexical references and array-extent context.
See [executed verification](verification/namespace-data.md).
