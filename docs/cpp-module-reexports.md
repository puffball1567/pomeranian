# Named source re-exports

An API module can forward selected source functions, typed constants and concrete aliases with
`export { Name as PublicName } from "./module"`. This permits a stable import
surface while implementation files remain separated by feature.

```ts
// settings.kirsrc
export const Width: int64 = 4;
export function add(value: int64, step: int64 = Width): int64 {
  return value + step;
}
```

```ts
// api.kirsrc
export { Width as Size, add as advance } from "./settings.kirsrc";
export { trimAscii as trim } from "std/text";
```

```ts
// main.kirsrc
import { Size, advance, trim } from "./api.kirsrc";
type Row = [Size]int64;
function result(): int64 { return advance(len(trim("  sensor  "))); }
```

Named re-exports can chain across modules, use aliases at every step, and share
canonical dependencies through diamond graphs. They forward the original
declaration rather than synthesizing functions. Defaults and capture-free
function values retain their defining-module context. Constants retain their
folded types and can be used in imported-derived constants, array extents,
defaults and ordinary expressions. Fixed arrays, records and owning strings
keep their existing independent value and automatic-cleanup semantics.

An export-from clause does not bind its public name inside the forwarding
module. That module needs a separate import to use the declaration locally.
A private local declaration or import may have the same spelling as the public
alias and refer to a different value. Duplicate public aliases and conflicts
with directly exported declarations are rejected, including two forwardings of
the same declaration under the same public name. Private or missing names,
dependency cycles, unsupported paths and module-root escapes reject compilation
before KIR emission. Existing import name/declaration and module graph limits
also apply to export-from clauses.

Re-exports are source-module API declarations. They do not create native C++/C
public wrappers or constant storage. To publish a native library API, declare an
explicit entry-module `export function` or `export c function` wrapper. A file
containing only re-export clauses is usable as a source API module, but is not
by itself a native library API. Source-file loading is required; stdin-only
input cannot resolve re-exports.

This feature supports explicit named function/constant/concrete-type export-from clauses,
including supported standard modules. [Local clauses such as `export { local }`](cpp-local-module-exports.md)
also publish existing declarations and imports. [Wildcard/type-only clauses](cpp-star-module-exports.md)
can aggregate public surfaces. [Default](cpp-default-module-exports.md) can be
forwarded explicitly with `export { default as Name } from "./module"`.
[Named generic functions](cpp-module-generics.md) retain their original
declarations, type parameters, constraints and defining-module defaults when
forwarded. Their source publication does not create a native public template.
[Namespace exports](cpp-namespace-exports.md) retain compiler-only views, including
type-only filtering. Resource/nominal type aliases and dependency classes remain unsupported.
No native linker, package manager, dynamic module runtime,
new KIR schema or runtime ownership representation is introduced. A scalar
freestanding-profile program may use this forwarding, subject to the existing
profile checks; host-native verification does not establish bare-metal or
cross-target execution.

`TestCPPFrontendModuleReexports` checks complete result values against
independent handwritten Go, transport and declaration identity, explicit
separate C++/C library wrappers, scalar freestanding-profile composition and
compiler success/rejection cleanup. Koichiro gates C++ compilation; ASan/UBSan and
Valgrind check compiler and generated-program paths. Executed evidence and LSan
availability are recorded in [compiler verification](koichiro-compiler-verification.md).
