# Source modules and exports

Status: relative named imports and explicit source exports are connected through
the checked frontend to both KIR targets. Declaration exports, named lists and
empty lists preserve the frontend's per-file visibility rules. Scalar function
exports can also be lowered to a separately compiled Go package or C++ header/
translation unit through the checked library path. `export c(...)` remains a
separate, unconnected source ABI contract. Go/package imports and foreign ABI
integration remain unconnected.

## Explicit exported components

```typescript
// types.km
export { Props };
alias Props<T> = { value: T, limit: T };
```

```typescript
// card.km
import { Props } from "./types";
export { Card, Limit };
const Limit: int64 = 21;
const Scale: int64 = 2;
function clamp(value: int64, limit: int64): int64 {
    return min(max(value, int64(0)), limit);
}
const Card = (props: Props<int64>): int64 =>
    clamp(props.value, props.limit) * Scale;
```

```typescript
// main.km
import { Card, Limit } from "./card";
export const App = (): int64 => Card({ value: 50, limit: Limit });
```

`Card` and `Limit` are importable; `clamp` and `Scale` are private to `card.km`
but remain usable inside that component. The three-file production example
prints `42` through both targets:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/exports/main.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/exports/main.km > program.go
go run program.go
```

Any ordinary export directive opts its file into explicit visibility. Multiple
directives accumulate; `export {}` exports no additional bindings and hides
unselected declarations. It does not affect declarations in another file.
Files without ordinary export directives preserve legacy selective imports.
A named list may precede its local declaration; inline declaration exports
provide the same visibility semantics.

Supported functions, capture-free components, scalar constants, value aliases,
fixed-width enums/defined types, constraints and concrete generic uses cross
these imports. Private dependency helpers keep their identities and remain
distinct from same-named helpers elsewhere. Public value methods on imported
types retain their existing method-visibility contract; receiver methods are
not themselves standalone export bindings.

The frontend checks import eligibility. The bridge validates each export's
checked local declaration identity, owning file, linked name and uniqueness;
it does not scan tokens or resolve names a second time. Empty-list metadata
is meaningful and accepted. Once visibility and names are checked, directives
introduce no runtime loader, module object, allocation, initializer or lifetime
operation. Directive reordering leaves the emitted program unchanged.

This is compile-time source visibility, not confidentiality or binary-symbol
hiding. No target public-name table, Go package API, C++ header or `ExportC`
flag is inferred. A selected entry can be private to its root file; exporting
a dependency does not make it an entry unless its file was supplied as a root.
The hosted CLI entry driver remains a separate execution mechanism.

## Legacy-compatible path

`examples/components/modules/main.km` imports `Card` from `card.km`, which
imports generic `Props<T>` from `types.km`. This follows the current frontend
rule that declarations can be selected by name without an `export` marker.

```typescript
import { Card } from "./card";
const App = (): int64 => Card({ value: 50, limit: 21 });
```

Both production CLI targets print `42`:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/modules/main.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/modules/main.km > program.go
go run program.go
```

Functions, capture-free const arrows, concrete value aliases, constraints and
supported generic specializations can cross checked relative source imports.
The frontend resolves the graph and scopes before KIR lowering. Duplicate
dependency helper names remain distinct, diamond imports reuse declarations
and concrete specializations, and unimported/transitive names are not made
visible by flattening. An entry must be declared in a requested root file:
a dependency's same-named helper cannot silently become the entry.

This is a closed-program link, not a public Go package or a separately compiled
C++ module interface. Concrete runtime declarations and instantiated generic
bodies must fit the connected profile; unreferenced unsupported globals are not
silently discarded. An unused generic declaration is not evidence that all
future instantiations work. Module initialization, captures and foreign imports
remain rejected. With legacy visibility, a dependency helper may still be
explicitly imported; omitting it from one import list does not make it private.
Use explicit source exports to restrict import eligibility.

Independent handwritten Go compares 1,456 inputs plus entry across a five-file
graph, with four additional panic/trap paths. Rejection, checked-AST reuse,
relocation, shared-specialization and production CLI tests are separate.
See the executed [verification record](verification-results.md#k3u-relative-source-module-linkage).

## Keep module visibility separate from ABI

The connected ordinary forms include `export function`, `export const` (including
component arrows) and `export { name }`. Source module visibility must not be
inferred from Go capitalization or mapped to KIR's existing `ExportC` flag.
`export c("symbol")` is a separate stable-symbol/layout/lifetime contract.
Publishing a callback-bearing props type internally must not accidentally
publish that representation as a C-compatible layout.

The frontend owns parsing, import/export resolution, declaration identities,
duplicate/missing-name diagnostics and compatibility with existing selectively
importable declarations. The bridge consumes checked public-name-to-declaration
mappings rather than resolving names again. Arrow lifting retains the exported
binding identity independently of synthesized function names. Future public
API mapping must preserve the module and value/type identities as well.

## Usable implementation stages

1. **Connected:** checked function and capture-free const-arrow exports with ordinary
   named imports between two source modules. Resolve private helper calls
   without exposing helpers as part of the public API. Preserve existing entry
   generation and reject unsupported exported value shapes explicitly.
2. **Connected for scalar function libraries:** Give Go and C++ stable
   collision-checked public entry names, with a mapping from source names where
   target spelling differs. The bridge emits a Go package and a C++ header plus
   translation unit, and independent consumers link against each artifact.
   The public profile is intentionally fixed-width scalar/void functions;
   aliases, records, callbacks and generic public contracts remain diagnosed.
   Go package visibility and C++ declarations/linkage are backend concerns;
   neither alters source-level import eligibility.
3. Exported aliases, supported scalar constants and concrete generic calls now
   connect with checked type metadata and cross-module specialization. Open
   generic library APIs remain future work: concrete private instances are not
   such an API. Other constant families, mutable globals, initialization order,
   classes and re-exports require their own semantics and remain diagnosed.
4. Independently connect explicit C ABI exports over validated ABI-safe types.
   Go output requires a real foreign-callable build/wrapper path before claiming
   C ABI availability; emitting an ordinary Go function is insufficient.

Tests must cover declaration and named-list spellings, component imports,
private-name rejection, missing/duplicate exports, same-name declarations in
different modules, deterministic relocation/serialization, observable call
ordering and handwritten-Go equivalence. Existing memory contracts apply
unchanged: ordinary export is not permission to transfer borrowed storage,
expose internal owners, or introduce user-managed deallocation. Add native
memory-tool workloads when exported calls introduce allocation/lifetime edges.

The relative closed-program path makes `source-module-imports` partial on both
targets. The checked scalar library path is a separate partial milestone: it
does not claim Go module import of arbitrary Kinmokusei packages, C ABI exports,
or a public type contract. Explicit source visibility broadens the existing
partial module goal without promoting the whole module/ABI goal to complete.

## Separate library verification

`CheckAndLowerLibrary` accepts one or more explicit root files and rejects
implicit visibility, dependency-only exports, generic public signatures and
non-scalar public types before KIR lowering. `kir.EmitLibrary` then emits either
a Go package or a C++ header/translation unit; private helper symbols are kept
out of the public surface. The native test builds an independent handwritten Go
oracle, a separate Go consumer package and a C++ static-library consumer. It
compares 1,092 boundary inputs per run (91 values × 12 public functions),
checks O0/O2 symbols and runs Valgrind, ASan, UBSan and a standalone LSan
control. This is an artifact/consumer check, not a claim that all source export
shapes are public-library compatible.

## Export verification

The six-file export matrix compares **91 values × 32 paths = 2,912 inputs plus
entry** against independent handwritten Go, alongside six dynamic failure
paths. It covers explicit/legacy mixed modules, private helpers, same-name
exports, constants, generic constraints/props/arrays, callbacks and methods.
Twenty rejected sources cover visibility violations, duplicate/missing names,
unsupported re-exports/forms/types and the separate C ABI boundary. Metadata,
per-file/multi-root, immutable AST and relocation checks are separate. Source
exports do not add C ABI flags or change already-checked runtime KIR.
Actual native-tool and regression results are in the
[verification record](verification-results.md#k3y-explicit-source-module-exports).
