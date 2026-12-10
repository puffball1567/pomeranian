# Collection method calls

Fixed arrays, owning `Array<T>` values and byte strings accept direct method
calls. The compiler translates these spellings to checked collection
operations. Values retain automatic copies and cleanup; method lookup adds no
runtime method table or manual memory operation.

```ts
function result(): int64 {
  const values: Array<int64> = [3, 1, 2]
  const selected = values.map((v: int64): int64 => v * 7)
                         .filter((v: int64): boolean => v > 7)
                         .toSorted()
  return selected.reduce((acc: int64, v: int64): int64 => acc + v, 7)
}
```

The [runnable example](../examples/collection-methods.kirsrc) returns 42 and
also checks string search and discarded concatenation. Literal keys such as
`values["map"](callback)` use the same checking as dot syntax.

## Supported spellings

The following **39 core array spellings** use the checked collection value rules.
The number counts source method mappings, not a percentage of C++ or TS APIs.
Together with the [fourteen checked array methods and nineteen Map methods](cpp-checked-value-methods.md),
the [six text value methods](cpp-text-value-methods.md),
[six text transforms](cpp-text-transforms.md),
[checked relative access](cpp-sequence-access.md),
[owning sequence snapshots](cpp-sequence-snapshots.md),
[checked hexadecimal conversion](cpp-text-hex.md),
[checked Base64 conversion](cpp-text-base64.md), and
[owning byte conversion](cpp-byte-api.md), [explicit UTF-8 conversion](cpp-text-utf8.md),
and [checked byte sizing](cpp-text-sizing.md), the collection method
tables contain **62 array, nineteen Map and 50 string spellings**. The three
read-only length/size property mappings are counted separately.

| Operations | Methods | Existing contract |
| --- | --- | --- |
| Transformation | `map`, `filter`, `flatMap`, `flat` | Typed callbacks; independent result storage; supported fixed/dynamic shapes and flattening depths. |
| Grouping | `partition`, `groupBy` | Fixed or owning input, ordered traversal, and independently owned groups. |
| Pairing | `zip`, `zipExact`, `unzip` | Positional pairs of two element types, a checked equal-length form, and independent left and right arrays. |
| Deduplication and set operations | `distinct`, `distinctBy`, `union`, `intersection`, `difference` | First-occurrence order and independently owned results. |
| Folding | `reduce`, `reduceRight` | An explicitly supplied initial accumulator with an exactly typed callback. |
| Predicates | `every`, `some`, `countIf` | Boolean callbacks; optional int64 indices; established short-circuit/order rules. |
| Finding | `find`, `findLast`, `findOr`, `findLastOr`, `findIndex`, `findLastIndex` | Checked `{ok, value}` records, explicit eager fallbacks or int64 indices. |
| Visiting | `forEach` | A void callback, including owning values and optional int64 indices. |
| Ordering | `toReversed`, `toSorted`, `toSortedBy` | Copies; default ordering for supported integer/bool/string elements, or typed comparator/key callbacks. |
| Copy editing | `slice`, `concat`, `toSpliced`, `withElement`, `with`, `toFilled`, `toCopiedWithin` | Independent results, with checked bounds or clipped positions depending on the operation. [Range edits](cpp-array-copy.md#range-edits-for-fixed-and-owning-arrays) |
| Value search | `includes`, `indexOf`, `lastIndexOf` | Exactly typed comparable values and optional int64 starting positions. |

The C++ emitter can combine nested array `concat` calls with builtin
scalar elements, strings or fixed arrays of strings into one result
construction. It stages the operands once in source order and preserves
snapshots across later effects. [Concat verification](verification/concat-fusion.md)

Fixed `concat` and fixed or owning `flat` can move strings and fixed
string arrays from private storage. Flattening visits rows in order.
Borrowed input elements are copied, so the result has independent storage.
[Nested string allocation comparison](verification/nested-string-move.md)

The following **nine string spellings** retain byte-string semantics:

| Methods | Existing contract |
| --- | --- |
| `concat` | Exactly one string suffix; an independent owning result. |
| `slice` | Explicit start/end byte bounds, using existing checked slicing. |
| `includes`, `indexOf`, `lastIndexOf`, `startsWith`, `endsWith` | A string needle and optional int64 byte position; existing clamping rules. |
| `replace`, `replaceAll` | Literal byte needles and replacements; no RegExp or dollar-token expansion. |

These are Pomeranian operations with familiar spellings. Strings do not become
UTF-16 strings. Floating equality still follows ordinary equality, including
NaN being unequal to itself; use an explicit predicate for different matching
rules. A failed `find` produces the existing checked record rather than JS
`undefined`. The API does not add JS dynamic coercion or npm compatibility.

## Inline array callback results

A typed `map` result supplies the expected element type to an inline arrow,
using the fixed or owning result shape selected by the receiver. A fold uses
the accumulator type supplied by an annotated parameter or inferred from the
seed. `forEach` supplies `void`, so an expression-bodied visitor can call a
function for its effects and discard the result. `arrayBoxTransform` checks
the arrow result against the existing Box payload type.

```ts
const input: Array<int64> = [1, 2]
const bytes: Array<uint8> = input.map(value => value === 1 ? 42 : 7)
const score = input.reduce((total: uint8, value: int64) => value === 2 ? 42 : 0, 0)
```

Explicit arrow result annotations take precedence. The callbacks still need
the operation's required signature and the fold still requires an initial
accumulator. See [array callback result verification](verification/array-arrow-result.md).

### Typed `flatMap` results

The destination type can also be inferred when checked chunks agree on their
element type. Different lengths or a mixture of fixed and owning chunks
produce an owning result. An empty literal gets its type from an eligible
array return elsewhere in the callback, including within a conditional or
`switch`. Inference still requires evidence for a single element type.
Number literals can take their type from a computed element, a typed spread
source in the same chunk, or a checked element in another return. All checked
elements must agree on the numeric type. Each literal is checked against
that width, and computed elements keep their types. When there is no numeric
type evidence, ordinary literal defaults apply. Fixed-only spreads with
numeric literals retain fixed chunks within the storage budget. Larger
chunks and spreads of owning arrays use owning storage.
Inference also reaches inline literals nested inside spreads. A nested
literal can get its element type from another spread or return. An inline
empty spread contributes no elements.
Builtin `concat(...)` calls in these callbacks also share element type
evidence across operands, conditional branches and returns. Empty operands
inherit the common element type, and the same inference applies when the
concatenation is used as a spread source.
Builtin array `.concat(...)` also infers the type of a literal receiver
from its arguments and other returns. A chain can mix calls to
`concat(...)` with calls to `.concat(...)`.
A conditional receiver can infer a shared element type from either branch
or a concatenation argument. Only the selected branch is evaluated. Equal
fixed lengths stay fixed, and different lengths can join into an owning
array. Two empty branches inherit the element type from the other operands.
An entire empty concatenation can also receive its type later in a chain,
from a spread sibling, or from a different callback return. The inferred
type can be a value type such as `string` or `boolean`.
A checked `T[0]` chunk supplies both the element type and the fixed zero
length to empty chunks in a conditional or block. This preserves a fixed
result when all callback chunks have the same fixed extent and the input
is fixed. A callback with an owning array branch still uses an owning
chunk.

```ts
const values: Array<int64> = [0, 1, 2]
const retained = values.flatMap(value => value === 0 ? [] : [value])
const tag: uint8 = 10
const bytes = values.flatMap(value => value === 0 ? [7, tag] : [8])
const payload: uint8[2] = [9, 10]
const packets = values.flatMap(value => value === 0 ? [7, ...payload, 8] : [])
const nested = values.flatMap(value => [...[7], ...[8, ...payload]])
const concatenated = values.flatMap(value => concat([7], payload, [8]))
const chained = values.flatMap(value => [7].concat(payload).concat([8]))
const conditional = values.flatMap(value => (value === 0 ? [7] : []).concat(payload))
const labels = values.flatMap(value => [].concat([]).concat(["ready"]))
const emptyBytes: uint8[0] = []
const fixedBytes = flatMap([0, 1], value => (value === 0 ? [] : emptyBytes).concat([7]))
```

For fixed input and output, the output length divided by the nonzero input
length supplies the callback's fixed chunk length. An `Array<T>` destination
supplies the element type to inferred callbacks on supported copyable fixed
inputs, owning inputs and Box payloads. Equal-length plain literal branches
keep a fixed chunk.
A conditional expression or a block with differing literal return lengths
uses an owning chunk. The block rule also covers `switch` cases.

```ts
const fixed: uint8[4] = flatMap([1, 2], value => [value === 1 ? 41 : 42, 7])
const input: Array<int64> = [0, 1, 2]
const bytes: Array<uint8> = input.flatMap(value => {
  if (value === 0) { return [] }
  return [42]
})
```

An inferred block with an owning destination can also combine literals, existing
arrays, function results and typed spreads. The returns keep their common
fixed chunk type when all lengths match. Otherwise, compatible chunks become
owning arrays on their selected return paths. The output `Array<T>` determines
the required element type. Explicit callback return types keep their ordinary
exact checking, and all normal paths must return a chunk.
The same rule applies to `condition ? left : right` in a callback return,
including nested conditions. Each condition is evaluated once and only its
selected branch produces a chunk.
For a fixed input and owning destination, the compiler can append each inferred
chunk directly to the output. The result can grow past the fixed-array limit
without creating an intermediate array of chunks.
The same path accepts a proven non-null named, specialized generic or borrowed
method callback. A callback that returns `Array<T>` can infer the owning
output type. A callback that returns a fixed chunk uses a typed `Array<T>`
destination to select an owning result, and the result reserves space for
the product of the fixed input and chunk lengths.
When the callback returns owning chunks, the result takes over the storage
of the first nonempty chunk. Later chunks transfer their elements in order.
Chunks are private callback results, and the input and captured values retain
their ordinary value or borrow semantics. This also applies to Box payloads.
Inferred returns such as `[42, ...bytes]` and `concat([42], bytes)` use
the destination's element type for literal segments, including segments
before the first spread. With owning inputs and Box payloads, fitting
all-fixed segments keep a fixed chunk shape. A typed `Array<T>` destination
also allows those segments to join into an owning chunk when their combined
extent exceeds the fixed storage budget.
The element hint follows the operands of nested concatenations, including
conditional operands and array literals used as builtin `.concat(...)`
receivers. Declared extension methods retain their ordinary receiver typing
and overload resolution.
Plain returned literals use the same storage rule. For example, with
`type Row = uint8[2049]`, a callback returning `[left, right]` can produce
an owning chunk when the destination is `Array<Row>`. Elements can also
have the maximum supported fixed rank, since the owning outer chunk uses
dynamic storage. Smaller literals keep their fixed shape.

```ts
function pair(value: int64): int64[2] {
  return [value, value + 1]
}
const pairs: Array<int64> = [1, 2].flatMap(pair)
```

See the verification for [contextual chunks](verification/flat-map-arrow-context.md),
[literal block returns](verification/flat-map-block-context.md),
[mixed chunks](verification/flat-map-join-context.md),
[conditional returns](verification/flat-map-select-context.md),
[fixed input with an owning result](verification/fixed-flat-map-owning-context.md),
[resolved fixed-input callbacks](verification/fixed-flat-map-callbacks.md),
[chunk storage transfer](verification/flat-map-chunk-storage.md),
[contextual spread chunks](verification/flat-map-spread-context.md) and
[nested concatenation](verification/flat-map-nested-concat.md),
[plain literal storage](verification/flat-map-literal-budget.md) and
[unannotated chunks](verification/flat-map-inferred-chunks.md) and
[numeric literal inference](verification/flat-map-numeric-inference.md),
[mixed literal chunks](verification/flat-map-mixed-literals.md),
[inferred spread chunks](verification/flat-map-inferred-spreads.md),
[nested spread chunks](verification/flat-map-nested-spreads.md),
[inferred concatenations](verification/flat-map-inferred-concat.md),
[inferred array concat methods](verification/flat-map-member-concat.md),
[conditional concat receivers](verification/flat-map-conditional-concat.md),
[empty concatenations](verification/flat-map-empty-concat.md) and
[fixed zero-length chunks](verification/flat-map-zero-shape.md).

## Grouping values

`partition(predicate)` returns `{accepted: Array<T>, rejected: Array<T>}`.
`groupBy(keyFor)` returns a `Map<K, Array<T>>` using the existing Map key rules.
Both accept fixed or owning arrays whose elements can be copied independently.
Callbacks take the element and optionally its original `int64` index. A
proven non-null callback or explicit fallback is required even for an empty
input. Each populated group preserves
input order. The Map's group key iteration order is unspecified.

```ts
const values: Array<int64> = [3, 8, 5, 2]
const {accepted, rejected} = values.partition((value: int64): boolean => value % 2 == 0)
const byParity = values.groupBy((value: int64): int64 => value % 2)
```

The free forms are `partition(values, predicate)` and `groupBy(values, keyFor)`.
Both calls preserve the input. The compiler snapshots the input before
evaluating the callback and moves private payloads into their output groups.
See [grouping verification](verification/array-buckets.md).

## Pairing arrays

`left.zip(right)` pairs elements by index up to the shorter length and returns
an owning `Array<[L, R]>`. `left.zipExact(right)` returns `{ok, value}` and
requires equal lengths. A length mismatch or an unrepresentable result length
returns `ok: false` and an empty array. Two empty inputs succeed.

`pairs.unzip()` takes an array of two-element positional tuples and returns
`{left: Array<L>, right: Array<R>}`. Each operand can be a fixed or owning
array of copyable values. The operands evaluate once from left to right. All
returned components own their values independently.

```ts
const names: Array<string> = ["width", "height"]
const values: int64[2] = [7, 9]
const pairs = names.zip(values)
const settings = mapFromPairs(pairs)
const {left, right} = pairs.unzip()
```

The free forms are `arrayZip(left, right)`, `arrayZipExact(left, right)`
and `arrayUnzip(pairs)`. [Pairing verification](verification/array-zip.md)

## Deduplication and set operations

`distinct()` keeps each value's first occurrence. `union(other)` keeps first
occurrences from the receiver followed by new values from `other`.
`intersection(other)` keeps only receiver values present in `other`.
`difference(other)` keeps only receiver values absent from `other`. The last
two operations also keep each distinct value once, in receiver order.

These operations accept fixed or owning arrays of the same element type,
using the existing Map key families. `distinctBy(keyFor)` can classify any
copyable element with a key from those families. It retains the first element
for each key and invokes the callback once for every element in source order.
The callback can accept the original `int64` index and must have a non-null
proof or fallback.

```ts
const values: Array<int64> = [4, 1, 4, 2]
const unique = values.distinct()       // [4, 1, 2]
const common = values.intersection([2, 4])  // [4, 2]
const parity = values.distinctBy((n: int64): int64 => n % 2)  // [4, 1]
```

The free forms are `arrayDistinct`, `arrayUnion`, `arrayIntersection`,
`arrayDifference` and `distinctBy`. [Verification](verification/array-set-ops.md)

## Lookup and evaluation

Class getters and function-valued fields retain precedence. A visible declared
extension group with the same selected name keeps its existing receiver,
overload and lexical-shadow checks, even if no receiver overload matches.
Imported extension aliases retain their defining identities. Private methods
in another source module do not intercept a builtin method in the caller.
Ordinary free functions and local variables with names such as `map` do not
replace builtin collection properties.

Method selectors are checked separately from canonical record field labels.
For example, the Go keyword `map` is valid in `values.map(...)`, literal member
selection and class method/getter names. Record field labels retain their
existing restrictions; this syntax does not change KIR record naming or layout.

The receiver runs once before explicit operands. Method chains preserve
intermediate owning values. Callback captures, fallback evaluation and traversal
use the same rules as the corresponding free operations. Callbacks may only
use the existing supported capture and ownership signatures.

## Boundaries

This increment adds direct calls. Saving a builtin method as a function value,
optional builtin calls such as `values.map?.(callback)` and explicit builtin
method type arguments are rejected. Declared source extensions retain their
existing saved/optional/generic call support. A wrapper arrow can invoke a
builtin method where an existing callback shape is needed.

Each operation keeps its own storage and shape limits. In particular,
`withElement` uses the existing fixed-array operation; fixed slicing/splicing
keeps compile-time shape checks, while owning arrays use their existing runtime
position rules. Allocating operations do not become freestanding just because
they are written as methods. Broader owner/borrow signatures and arbitrary
external C++ member discovery remain separate work.

See [source method lookup](cpp-module-extensions.md) and
[compiler verification](koichiro-compiler-verification.md).
