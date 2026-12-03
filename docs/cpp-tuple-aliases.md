# Positional tuple aliases

Tuple types can be named with transparent aliases at module scope or inside
functions and blocks. Aliases resolve to the existing ordered tuple fields.
The aliased type keeps its element order, copy rules and ownership behavior.

```typescript
type Pair = [string, Count,];
type Count = int64;
type Rows = Array<Pair>;
type Reader = (pair: Pair) => Count;

function total(rows: Rows): Count {
  let result = 0;
  for (const [, value] of rows) {
    result += value;
  }
  return result;
}
```

Module aliases can refer to aliases declared later in the same module.
Dependencies are resolved before function checking, including through
nested arrays, records and callbacks. Unknown and recursive dependencies
are compiler errors even for unused aliases.

Source modules can export tuple aliases, import them under another name,
re-export them and use them through a namespace import.

```typescript
// pairs.kirsrc
export type Pair = [string, int64];
export function snapshot(table: Map<string, int64>): Array<Pair> {
  return table.pairs();
}

// main.kirsrc
import {Pair as Entry, snapshot} from "./pairs.kirsrc";

function rebuild(rows: Array<Entry>): Map<string, int64> {
  return mapFromPairs(rows);
}
```

Local aliases resolve in declaration order and can reference an enclosing
constrained type parameter. A nested block can shadow an outer local
alias. Compound generic aliases require a copy proof for every stored
type parameter. [Local aliases](cpp-local-type-aliases.md)

```typescript
function pair<T extends comparable>(left: T, right: T): [T, T] {
  type Pair = [T, T,];
  const result: Pair = [left, right];
  return result;
}
```

Tuple syntax accepts up to 64 elements and an optional trailing comma.
An explicit singleton tuple uses `[T,]` and the empty tuple uses `[]`.
The unmarked singleton form `[T]` is unsupported. Fixed arrays keep their
`[N]T` syntax. The parser distinguishes a tuple's top-level commas from
commas in generic arguments, callback parameters, nested records and
constant array-bound expressions.

Tuple literals need a declared or contextual tuple type. Destructuring
snapshots the value once, and indexing requires a compile-time position.
[Element writes](cpp-tuple-writes.md) use the same position checks and the
existing mutable value-path rules.
Aliased tuples can appear in nested arrays, records, callback signatures,
class fields and method/getter results. The existing limits for generic
declarations, resource payloads, allocation profiles, native public ABI,
dynamic-arity spread and dynamic tuple indexing apply.

Aliases erase during frontend type checking. Integer/Boolean tuples can
use the existing freestanding profile with a sufficient record-field
budget. A two-element tuple requires `-freestanding-max-record-fields 2`.
Owning strings and arrays require the hosted profile.

The runnable example combines aliases, callbacks and Map pair snapshots
and returns 42.
[Example](../examples/tuple-aliases.kirsrc) · [Verification](verification/tuple-aliases.md)

[Tuple spread and rest](cpp-tuple-spread.md) compose these aliases,
including empty tails and fixed-array segments.

[Tuple sequence operations](cpp-tuple-sequences.md) provide length,
uniform fixed-array conversion and direct snapshot iteration.
