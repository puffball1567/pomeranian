# Generic functions across source modules

Ordinary named generic functions can be shared between source files. Direct
exports, local export lists and default named declarations/references preserve
the original generic function, its type parameters and its constraints.

```ts
// operations.kirsrc
export function twice<T extends integer>(value: T): T {
  return value + value;
}
function copy<T>(head: T, tail: T = head): Array<T> {
  return [head, tail];
}
export { copy as duplicate };
export default copy;
```

```ts
import Copy, * as Ops from "./operations.kirsrc";
function result(): int64 {
  const words = Copy<string>("hello");
  const numbers = Ops.duplicate(int16(21));
  return int64(Ops.twice(arrayRead(numbers, 0).value)) + len(words);
}
```

Named imports and aliases, named default selections, `export { Name } from`,
`export *` and local publication of imported functions use the same defining
symbol. Star diamonds do not copy or instantiate another declaration. Stars
continue to omit default exports; a named re-export can forward a default.

## Calls and defining-file context

Existing explicit/inferred type-argument rules apply after import resolution.
Generic-to-generic forwarding and ordinary recursion retain type parameters and
constraints. The supported scalar/value and fixed/dynamic-array signature
shapes, defaults, rest parameters and spread calls compose across module
boundaries. Type-only imports cannot select functions. Missing inference
evidence and mismatched constraints remain compile-time errors.

[Type parameter defaults](cpp-type-parameter-defaults.md) retain the defining
module's aliases and apply after explicit arguments or available inference
evidence. Partial explicit lists use those defaults for trailing parameters.

Defaults are checked and evaluated in the defining function's module. An omitted
default may reference private module constants/functions, imported dependencies,
earlier parameters or a supported generic default factory. A same-spelled value
in the importing file does not replace it. Private default adapters preserve all
type parameters and constraints, including parameters used only by an omitted
default or an empty rest array.

No runtime type dictionary or namespace object is introduced. KIR retains one
generic declaration and ordinary checked calls; the existing C++ backend emits
templates. Automatically owned values retain ordinary copy/cleanup behavior.

## Source API and native API

Generic source publication is independent of native library publication.
In a loaded source file, `export function identity<T>(value: T): T` publishes a
source name but does not create a public C++ template wrapper. This also applies
to the entry file. Explicit concrete wrappers remain the native boundary:

```ts
import { twice } from "./operations.kirsrc";
export function Twice(value: int64): int64 { return twice(value); }
export c function twiceC(value: int64): int64 { return twice(value); }
```

`export c` on a generic declaration, a generic executable entry and a library
containing only source generic publications reject. Stdin-only source generic
publication also rejects; module loading is required.

## Current limits and verification

Concrete [generic function values](cpp-generic-function-values.md) also compose
with these imports and publications. [Module-level generic arrows](cpp-module-arrows.md) use the same source exports.
This does not add generic local arrows/type aliases,
generic overload-group publication, new constraints, general nested generic containers,
polymorphic recursion, owner/reference specializations or a native template ABI.
Named generic defaults are supported; anonymous generic default functions remain
unsupported. Unresolved generic KIR still rejects the freestanding profile.
Existing graph, declaration, expression and generic-expansion limits apply.

`TestCPPFrontendModuleGenerics` uses two publication forms over multi-hop/star
diamond graphs. Complete results for twelve scalar/string families are compared
with handwritten Go, including all integer widths, floating payload bits,
NUL/non-ASCII strings, fixed/dynamic arrays, constraints, defaults and rest calls.
Separate C++/C clients exercise concrete wrappers around generic dependencies
and concrete string/record/array instantiations. Compiler success/rejection
paths, stable KIR transport and defining-function identity are checked alongside
Koichiro before compilation, ASan/UBSan and Valgrind. See
[executed verification](koichiro-compiler-verification.md) for measured results and
LSan availability.
