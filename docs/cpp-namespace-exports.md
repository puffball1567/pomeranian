# Namespace publication and nested qualification

`export * as Name from "./module"` publishes the public surface of a source file
or supported standard module as a compiler-only namespace view. It introduces
no local binding in the forwarding file.

```ts
// facade.kirsrc
export * as Text from "std/text";
export * as Ops from "./operations.kirsrc";
export type * as Types from "./types.kirsrc";
```

```ts
import { Ops, Text } from "./facade.kirsrc";
import type { Types } from "./facade.kirsrc";
type Word = Types.Word;
function result(): Word {
  return Ops.twice(Word(3)) + len(Text.trimAscii(" hello "));
}
```

Named/default/namespace imports, named export-from, local export lists and stars
can forward these views. For example, another module can use
`export * as API from "./facade.kirsrc"`; its consumer can call
`API.Ops.twice(...)` and use `API.Types.Word` in a type annotation. Qualified
constants, imported-derived array bounds and concrete aliases preserve their
defining-module context. Normal record/array projections continue after a public
value leaf, such as `API.Ops.Config.text`.

## Identity and defaults

Aliases and canonical star diamonds retain the same immutable defining view.
Distinct namespaces with the same public star name remain ambiguous unless an
explicit publication resolves the conflict. Explicit export conflict rules
remain unchanged.

A namespace may be a default via `export * as default from "./module"`, or by
importing a namespace and selecting it with `export default Local` /
`export { Local as default }`. The namespace itself may contain a default member.
As before, ordinary and type-only stars omit the public name `default`.

Views resolve ordinary functions, typed callbacks, generic functions and
ordinary overload groups through their existing checked calls/signatures. They
do not clone definitions, add runtime dispatch or expose private declarations.
Namespace identities are erased before KIR; only resolved function/constant/type
references remain.

## Type-only views

`export type * as Types from "./module"` admits only public types. Type-only
namespace imports, local type lists, typed named export-from and type-only stars
also preserve filtered views. Later ordinary aliases of a filtered view cannot
recover its original functions or constants.

These namespace qualifiers remain distinct from an ordinary transparent type
alias. Concrete types are resolved through qualified members. Empty namespace
views are allowed, but do not acquire a runtime value representation.

## Limits and verification

- Each immutable view contains at most 4096 resolved value/type leaves. Qualified
  paths contain at most 32 members after the importing namespace root. Existing
  4096 total namespace import-binding, module graph and clause limits still apply.
- Public views are snapshots of checked source declarations, without runtime
  initialization, JavaScript live objects or dynamic property lookup. Bare or
  computed namespace values reject. Namespace root shadowing, including generic
  parameter bindings, remains unsupported.
- Namespace-only publication does not create a native library API. Explicit
  supported native wrappers remain required. A scalar freestanding source graph
  may use views subject to the existing profile checks.
- These are source-module namespaces, not native C++ namespace declarations or
  general native header discovery. Compiler input guards are not total compiler
  memory, runtime heap or execution-time bounds.

`TestCPPFrontendNamespaceExports` compares complete scalar/string/array/record
results with handwritten Go through nested namespace defaults and star diamonds.
Separate matrices execute generic and overloaded functions through namespace
publication. Type-only forwarding, private-member rejection, alias collisions,
view/import limits, separate C++/C wrappers, scalar freestanding composition and
compiler cleanup are also checked. Koichiro gates C++ compilation; ASan/UBSan and
Valgrind check compiler and generated-program memory paths. See
[executed verification](koichiro-compiler-verification.md) for measured results and
LSan availability.
