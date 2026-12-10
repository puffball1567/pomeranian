# Flattening owning and mixed arrays

`flat` removes declared array layers in row-major order and returns an
independent value. Fixed and owning array dimensions can be mixed. A stage
containing a variable-length dimension returns `Array<T>`; a wholly fixed
stage keeps its checked fixed extent.

```ts
function flatten<T extends comparable>(rows: Array<Array<T>>): Array<T> {
  return flat(rows)
}

function result(): int64 {
  const rows: Array<Array<int64>> = [[20], [], [22]]
  const values = flatten(rows)
  return arrayRead(values, 0).value + arrayRead(values, 1).value
}
```

The [standalone example](../examples/dynamic-flat.kirsrc) also combines fixed
outer dimensions, a named depth and an independent changed copy. It returns 42.

| Input | Result after one level |
| --- | --- |
| `Array<Array<T>>` | `Array<T>` |
| `Array<[M]T>` | `Array<T>` |
| `[N]Array<T>` | `Array<T>` |
| `T[N][M]` | Existing checked `T[N*M]` |

An element can itself be a supported record, owning array, fixed array or
capture-free function value. Flattening does not enable equality on otherwise
noncomparable elements. A nullable function element retains its null value;
use a non-null fallback before invocation.

## Depth and type checking

The default depth is one. `flat(value, depth)` accepts compile-time integer
depths in `1..7`, including typed module constants and pure constant expressions.
Each stage needs an explicit array shape in its declaration. Depth cannot look
through an opaque type parameter or depend on which concrete callers happen
to exist. Too many levels, runtime depths, noninteger depths and unused type
arguments such as `flat<int64>(value)` are rejected.

For example, `[2][1]Array<int64>` at depth two first produces a fixed
`[2]Array<int64>`, then an owning `Array<int64>`. `Array<[1]Array<int64>>`
at depth two produces an owning array at both stages. Named depth and mixed
shapes reuse existing constant-bound parsing and ordinary typed `array-flat`
operations; no new opcode or runtime depth dispatcher is added.

Owning stages require recursively copyable elements. Numeric, integer,
signed/unsigned, floating, ordered and comparable bounds provide the symbolic
leaf proof. Unknown ownership, resource owners, lexical references, maps and
other capabilities remain rejected. Zero extents do not bypass type, copy or
fixed-shape checks. Existing fixed-array rank/extent caps, owning storage depth
limits and hosted-memory requirements remain in force. Owning flattening does
not add a public container ABI or freestanding allocation.

## Evaluation and memory

The source expression is evaluated once, including empty input, zero-width
rows, multiple levels and a discarded result. Every stage keeps its source alive and owns its result.
[Stable inputs may be read through an internal borrow](cpp-array-read-borrowing.md);
temporary roots retain owning snapshots. Inner buffers and owning record fields retain normal value copies;
changing a result does not change an original array. Empty rows contribute no
elements and do not force capacity. Storage grows from actual row contents;
there is no guessed maximum allocation or recoverable-allocation contract.
Ordinary copies and buffer growth can allocate.

`flatMap` on a fixed input can also return dynamic chunks through the existing
fixed mapping followed by checked owning flattening. Its callback/environment
retain their fixed-array evaluation and null-guard rules: an empty input makes
no callback invocation; a nonempty input still invokes callbacks returning
empty chunks. Dynamic-input flatMap retains its separately checked non-null
callback and one-chunk traversal. Explicit `flat` depth does not change how
many layers a flatMap chunk contributes.

## Verification

`TestDynamicArrayFlatContractAndTransport` checks fifty concrete mixed shapes,
metadata, fixed caps, snapshots, memory profile and deterministic KIR transport
and C++ emission. `TestDynamicArrayFlatGenericProof` separately checks declared
copy bounds, empty shapes and capability rejection.

`TestCPPFrontendDynamicFlat` compares 512 input pairs across twelve types with
handwritten generic Go. Each type exposes sixteen complete scalar/string
arrays, two complete record arrays with all callback projections and presence
flags, plus flattened nullable callbacks and a safe fallback. Cases cover
ragged rows, fixed/dynamic mixtures, depth seven, named/pure depths, empty and
zero-width arrays, fixed/dynamic flatMap, module re-exports, conditional values,
loop-carried results and independent updates. Floating copies preserve exact
NaN payload/sign and signed-zero bits; strings preserve every byte.

Sixteen effect rows check dynamic/mixed inputs, zero-width rows, captured
fixed-input chunks and discarded empty results against handwritten Go trace
`12345789` with eight calls when reached, zero otherwise. Twenty-four compiler
inputs cover six accepted and eighteen normally rejected sources. Actual
native modes and results appear in [compiler verification](koichiro-compiler-verification.md).
