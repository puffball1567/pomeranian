# Extension methods across source modules

Functions with an explicit `this` parameter can be published and imported as
source extension methods. Named aliases and default imports select the original
declaration without creating another implementation or a runtime method table.

```ts
// operations.kirsrc
function seed(): int64 { return 3 }
export function plus(this: int64, step: int64 = seed()): int64 {
  return this + step
}
export default plus
```

```ts
// main.kirsrc
import Add, { plus as increment } from "./operations.kirsrc"

function result(): int64 {
  let value: int64 = 39
  const saved = value.increment
  value = 0
  return saved()
}
```

The [runnable example](../examples/module-extensions/main.kirsrc) returns 42 and
also calls a default alias through a re-exporting module. Missing defaults keep
their defining-file helpers; a same-spelled caller function does not replace
`seed`. Supported generic inference, constraints, type defaults, homogeneous
rest packs, optional direct calls and immutable saved-reference rules compose
with source imports.

## Publication and identity

Direct source exports, local export lists, default named declarations/references,
named export-from, local forwarding and star diamonds retain the same defining
symbol. Nongeneric extension overload groups publish their supported candidates
together and use existing exact receiver/type/arity rules. Default adapters for
imported groups remain visible without exposing the defining module's private
helpers. Generic overload groups remain unsupported.

Use the imported local name as the selector: `value.increment()` in the example.
The original name `value.plus()` is not installed by importing it only as
`increment`. A namespace import permits function-style calls such as
`Ops.plus(value)` for a single declaration; it does not implicitly install an
unqualified `value.plus()` selector. Overloaded methods retain member-call and
contextually annotated bound-reference rules.

Private extension methods stay within their defining module. Two files may use
the same spelling without their candidates leaking into each other's functions.
Direct calls in nested immutable arrows and saved aliases preserve lexical
identity and shadowing. A local variable matching the imported selector still
shadows the extension. Field/getter lookup retains the original property name
and takes precedence over extension lookup.

## Native interfaces and limits

Source extension publication is independent of native API publication, including
in the loaded entry file. Export concrete ordinary wrappers for native clients:

```ts
import { plus } from "./operations.kirsrc"
export function Run(value: int64): int64 { return value.plus() }
export c function runC(value: int64): int64 { return value.plus() }
```

An extension-only source publication does not create a native C++ wrapper.
Direct extension C ABI exports reject. This does not add imported source value
classes, generic class layouts, new implicit conversion ranking, escaping or
mutable captured environments, first-class rest methods, broader ownership or
lifetime signatures, or native template ABI publication. Existing module-root,
cycle, graph, declaration and expression limits remain in force.

Module binding records a private resolved extension identity while retaining
the source property name for field/getter precedence and shadowing. This metadata
does not enter KIR; checked generic functions, value parameters and ordinary
calls remain the representation. Memory management is unchanged.

Complete handwritten-Go comparisons, C++ clients, C ABI wrappers and compiler memory results
are recorded in [compiler verification](koichiro-compiler-verification.md).

[Saved rest methods](cpp-saved-rest-methods.md) support inferred const bindings,
immutable aliases and local ordinary/optional calls without exposing general
rest function pointers.
