# Module type and constant dependencies

Type aliases and typed module constants share an iterative dependency resolver.
An array extent can now refer to a constant even when that array is itself the
declared type of another constant. Dependencies can alternate between type
aliases, scalar constants and aggregate constants; source order is immaterial.

```ts
type Row = int64[WIDTH];
type Packet = { name: string; values: Row };
const DEFAULT: Packet = { name: "sensor", values: [3, -7, 9] };
const WIDTH: uint8 = uint8(len(SEED));
const SEED: boolean[3] = [true, false, true];
const ROWS: int64 = len(DEFAULT.values) - 1;
const TABLE: Packet[ROWS] = [DEFAULT, DEFAULT];

function read(index: int64): Packet { return TABLE[index]; }
```

Scalar aliases used in conversions are also dependencies. The same resolver
handles aliases in nested record fields and array elements, callback signatures,
function defaults and target-defined integer types. Ordinary local shadowing
affects value expressions, not module-constant names in array type extents.

## Resolution and diagnostics

The frontend collects module declarations, resolves the dependencies needed to
parse each type/initializer, then type checks and folds constant values. It does
not guess a length or substitute a placeholder type. Suspended declarations
resume after the requested dependency is ready. An explicit work stack handles
long chains without recursively following declarations on the native stack.

Value references come from parsed expressions, not a token-name search: record
field names and strings that happen to spell a declaration name are not value
dependencies. Scalar aliases needed to recognize conversion syntax resolve
before parsing that conversion. Unknown dependencies, duplicate declarations,
invalid constant operations and type/shape mismatches reject the compilation.

Cycles through types and values are errors, including unused declarations:

```ts
type Row = int64[SIZE];
const DATA: Row = [1];
const SIZE: int64 = len(DATA); // Row -> SIZE -> DATA -> Row
```

Lazy evaluation does not hide a dependency cycle. A reference inside an
unselected branch still participates in dependency resolution and type checking.
Function calls do not become compile-time functions, and a user function
shadowing a builtin name is still rejected in constant initializers.

## Preserved contracts

- Lengths must be integers in 0..4096. Negative, boolean, string and overflowing
  values are rejected; existing nesting, rank and aggregate size limits apply.
- Array length positions and `stringToBytes` lengths accept pure typed
  [constant expressions](cpp-constant-bounds.md), including forward references
  and aggregate/string projections. Runtime names and user calls are rejected.
- `repeat`/`slice` builder bounds and `flat` depth accept named integer constants
  and pure [constant expressions](cpp-constant-bounds.md), with their own ranges.
- Fixed-width arithmetic, lazy operations, aggregate expansion limits and
  independent value-copy semantics are unchanged.
- Constants and aliases are compile-time declarations, not runtime globals or
  initialization functions. Hosted string leaves still require hosted memory;
  integer/boolean tables may use the bounded freestanding profile.
- [Exported source constants](cpp-module-constants.md) are resolved in their
  defining module before checking the importer. Imported values can seed local
  constants, array extents and defaults. [Imported concrete aliases](cpp-imported-module-types.md)
  seed the same resolver with their defining-module shapes; no runtime function
  executes during compilation.
- Nominal/generic/recursive types, callable constants and general compile-time
  function/layout evaluation remain outside this feature.

## Verification

Tests cover all 720 permutations of six interacting declarations, a 256-link
alternating type/value chain, target-dependent integer aliases and invalid
cycles/lengths. Generated hosted, freestanding and separately linked public C++
library programs are compared with independent handwritten Go. Sanitizer and
Valgrind checks cover both generated applications and compiler success/rejection
cleanup. Cross-width metadata checks do not claim execution on foreign targets.
See [recorded compiler verification](koichiro-compiler-verification.md).
