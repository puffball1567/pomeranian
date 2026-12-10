# Exported source constants

Source modules can publish explicitly typed compile-time values with `export
const`. Named relative imports accept aliases and use the same visibility rules
as source function imports.

```ts
// settings.kirsrc
export const Width: int64 = 4;
export const Label: string = "sensor";
export const Bytes: [Width]uint8 = [0, 1, 127, 255];
const Hidden: int64 = 91;
export const DefaultValue: int64 = Hidden + Width;
```

```ts
// main.kirsrc
import { Width as N, Bytes, DefaultValue } from "./settings.kirsrc";
export const Count: int64 = N - 1;
type Row = [Count]int64;

function read(value: int64 = DefaultValue): int64 {
  const copy = Bytes;
  return value + int64(copy[2]);
}

function result(): int64 { return read(); }
```

The entry must be supplied as a source file so the loader has a module base path.
Dependency modules resolve and fold their declarations before the importer is
parsed and checked. Imported values therefore work in local module constants,
named fixed-array extents, function defaults and ordinary expressions. Local
parameters and block bindings can shadow imported names in value expressions.

Supported values retain the existing constant evaluator's types and limits:
eight fixed integer widths, binary32/binary64 floating values, booleans, byte strings, fixed arrays and structural
records with supported leaves. Existing scalar/string/aggregate folding rules
apply. Arrays and records use independent value copies; local mutation cannot
change an imported constant. Owning string values use automatic C++ cleanup.

Canonical nested and diamond dependencies are loaded once. Private constants
and helpers stay in their defining module. Missing/private exports, duplicate
aliases, declaration collisions, dependency cycles, invalid constant operations
and incompatible types reject compilation before KIR emission. An imported or
local runtime function named like a constant builtin is never evaluated by the
constant folder.

Source constants disappear before runtime KIR function generation and introduce
no runtime global storage, initialization functions or KIR schema changes.
`export const` does not publish a C++/C variable. Native library APIs can expose
function wrappers using constants privately; a constants-only source file is
not a native library API. Stdin-only constant publication and `export c const`
are rejected. [Named export-from clauses](cpp-module-reexports.md) can forward
constants through a source API module. [Local export clauses](cpp-local-module-exports.md)
can publish private or imported constants under public aliases.
[Imported concrete aliases](cpp-imported-module-types.md) also work in constant
annotations and bounds. [Wildcard clauses](cpp-star-module-exports.md) also
forward public constants. Runtime initializers and native
public constant storage remain unsupported.

Existing source-file/module-graph limits and per-value folding budgets remain
in force. They do not establish a whole-build memory bound, a runtime allocation
budget, execution-time bounds or bare-metal execution support. Bounded scalar
constants also work in the existing freestanding profile; hosted strings still
require hosted memory when present in runtime values.

`TestCPPFrontendModuleConstants` checks transport, rejection diagnostics,
complete-value comparisons with independent handwritten Go, separate C++/C
library clients and a scalar freestanding-profile program. Compiler and generated
program memory checks use Koichiro before C++ compilation, ASan/UBSan and Valgrind.
Executed results and any unavailable sanitizer modes are recorded in
[compiler verification](koichiro-compiler-verification.md).

[Floating constants](cpp-floating-constants.md) add width-preserving arithmetic,
comparisons, scalar representation casts, conversions and classification.
