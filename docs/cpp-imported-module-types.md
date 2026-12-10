# Imported structural type aliases

Source modules can publish concrete transparent aliases with `export type`.
Ordinary named imports may select both types and values. A type-only import
requires actual type exports and rejects exported functions or constants.

```ts
// shapes.kirsrc
const Width: int64 = 4;
export type Word = uint8;
export type Bytes = [Width]Word;
export type Message = { code: int16; text: string };
export type Action = (value: int64) => int64;
```

```ts
// api.kirsrc
import type { Bytes, Message, Action } from "./shapes.kirsrc";
export { Bytes as Packet, Message, Action };
```

```ts
// main.kirsrc
import { Packet, Action } from "./api.kirsrc";
import type { Message } from "./api.kirsrc";
const Width: int64 = 99;
const Data: Packet = [0, 1, 127, 255];
function result(): int64 { return len(Data); }
```

`Packet` still has four elements: its definition is resolved in `shapes.kirsrc`
before the importing module is parsed. Private constants used to define a type
do not need to become public. Importer bindings do not rebind those constants.
Imported aliases can seed further aliases, constant annotations, function and
callback signatures and fixed-array bounds. An imported scalar alias can also
name an explicit conversion, including in a pure constant-bound expression.

Supported shapes are concrete integer/boolean/floating/complex scalars, byte
strings, fixed arrays, structural records, function signatures and existing
accepted `Array<T>`/`Map<K,V>` shapes. The underlying type checker continues to
enforce element, key, field and shape restrictions. Alias names are transparent;
they do not create nominal identities, runtime type objects, constructors or
native public `using` declarations. Float/complex aliases have signature-emission
evidence in this increment; it adds no floating/complex arithmetic.

Both local and named export-from clauses can forward an alias under new names.
Nested and canonical diamond graphs retain existing loading/visibility rules.
Public type and value exports share one namespace. Duplicate or conflicting
public names reject compilation, even for equal underlying types. A local
clause selecting a name that denotes both a private type and value is ambiguous
and rejected. Import aliases cannot collide with local declarations or override
the reserved pointer-width/C data-model names. Ordinary imports infer the
export's kind; `import type` requires a type. Types create no runtime value
binding. Missing/private names, type/value misuse, invalid type expressions and
module/type cycles reject before KIR emission.

Scoped native enums and standalone native owner aliases additionally use the
[native type publication profile](cpp-native-type-modules.md), including
supported enum arrays/records/callbacks. General owning/reference/source-class
aliases, generic/recursive aliases and function-local type declarations remain
outside this scope.
Both ordinary lists and [type-only lists/stars](cpp-star-module-exports.md)
can forward aliases. [Default type aliases](cpp-default-module-exports.md) use
`export type { Alias as default }` and `import type`. These limits do not weaken existing ownership,
borrow, native binding or Koichiro contracts. Native library APIs still require
explicit supported entry-module function exports; type-only source publication
is not a native library API. Stdin-only public type declarations are rejected.

Source-file and graph limits remain in force. The graph's 4096-declaration cap
now counts resolved aliases as well as functions/constants. Exported type
structures have a maximum nesting depth of 32, alongside existing per-type
size/shape limits. These compiler guards are not total-build-memory, runtime
allocation, stack or execution-time guarantees. There is no new KIR schema,
runtime initialization or manual memory operation. A restricted scalar/fixed-
array program can use imported aliases in the existing freestanding profile;
host-native checks do not prove bare-metal or cross-target execution.

`TestCPPFrontendImportedModuleTypes` covers alias-defined integer/string/record/
array values, callbacks, dynamic arrays/maps, private defining-module extents,
constant-bound conversions, separate C++/C wrappers, restricted freestanding
composition and compiler success/rejection cleanup. Complete results are compared
with independent handwritten Go. Koichiro gates C++ compilation; ASan/UBSan and
Valgrind exercise compiler and generated programs. Executed results and LSan
availability are recorded in [compiler verification](koichiro-compiler-verification.md).
