# Context from earlier generic arguments

An ordinary generic call can use the types of already checked operands to
contextualize a later argument:

```ts
function values<T>(seed: T, items: Array<T>): Array<T> { return items }
function identity<T>(value: T): T { return value }
function apply<T extends comparable>(value: T, callback: (value: T) => T): T {
  return callback(value)
}

function result(): int64 {
  const numbers = values(int8(0), [20, 22])  // Array<int8>
  const empty = values(int8(0), [])         // Array<int8>
  return int64(apply(arrayRead(numbers, 0).value, identity)) + 22 + len(empty)
}
```

The [standalone example](../examples/argument-context.kirsrc) also checks owning
NUL/non-ASCII strings and returns 42.

## Evidence and limits

The frontend checks operands from left to right. Before checking an ordinary
argument, it infers type arguments from earlier checked operand types. If every
type parameter used by that formal parameter has evidence, substitution
supplies a complete context. Unrelated parameters may still be unknown:

```ts
function prefix<T, TT>(seed: TT, items: Array<TT>, tag: T): Array<TT> {
  return items
}

// TT is int8 while T remains unknown until the final boolean operand.
function example(): int64 {
  const bytes = prefix(int8(0), [20, 22], true)
  return int64(arrayRead(bytes, 0).value) + 22
}
```

Parameter names match exactly, including names such as `T` and `TT`.
Dependencies recurse through fixed/owning arrays, records and callable slots.
All type parameters still need evidence or a permitted declared default before
the complete call is accepted. A partially known formal does not become a
partially guessed context.

Context can choose supported scalar literal widths, fixed/owning array literal
shapes, nested record fields, concrete or scoped generic function references,
typed null callbacks and conditional callable branches. Array/record spreads
and rest packs retain their existing checked lowering. A callback after a
typed value may use that evidence; one before it cannot infer from the later
value. This is not result-context inference, overload ranking, source generic
arrow inference or arbitrary lookahead.

Explicit type arguments keep their existing priority. Ordinary inferred
operands do not preselect defaults. For example, a declaration
`function copy<T = uint8>(value: T): T` still infers `int64` for `copy(300)`.
The existing empty-final-rest rule can use declared defaults when an empty pack
supplies no evidence.

Already typed operands keep their types. An `int64` variable does not become
`int8`, and a fixed-array variable does not become an owning array merely
because the expected type differs. Literal range, shape, constraint and exact
callback arity/result checks remain in effect. An earlier `int8` operand permits
a later literal 42 but rejects 128. A generic body's unresolved integer
parameter still requires an explicit typed unit such as `I(1)`; this change
does not make an untyped literal valid for every possible type.

## Representation and evaluation

Context inference and parameter-name/dependency handling are separate frontend
units. They inspect checked types, without evaluating or reordering operands.
The frontend emits ordinary complete type arguments and already typed values.
KIR's existing validation, ownership inference, value snapshots and C++
templates remain responsible for execution. No KIR field/opcode, erased type
dictionary, runtime conversion policy, closure allocator or memory-management
mode is added.

Owning literals retain ordinary allocation and copying costs. Null callbacks
still need the existing optional/coalesced handling before use. The examples
never invoke a null function pointer directly. Capturing generic closures,
resource-bearing specializations and public native templates retain their
existing boundaries.

## Verification

`TestCPPFrontendArgumentContext` checks deterministic KIR transport, then
compares 1,280 input pairs across twelve integer, boolean, floating and string
families with handwritten generic Go. Each type exposes ten complete arrays
and eleven scalar/fixed-pair values. The matrix composes empty/nested literals,
contextual generic references, typed nulls and callable selection, partial
dependencies, exact parameter names, generic forwarding, module re-exports,
spreads, rest packs and independently mutated copies. Floating copies retain
exact NaN payload/sign and signed-zero bits without normalization; strings
retain every byte. A separate result checks that a `uint8` default does not
bias the inferred `int64(300)`.

Sixteen reached/unreached signed-boundary rows check array-element order,
callback invocation and source-order record fields: trace `12346785` with eight
calls when reached and zero otherwise. Twenty-seven compiler inputs cover nine
accepted graphs and eighteen normally rejected cases, including range errors,
typed-value mismatches, missing earlier evidence, unsupported implicit
conversion and universal-body checks.

Koichiro precedes native compilation. Generated programs and compiler inputs use
ASan/UBSan and full Valgrind; LSan requires an independent working leak control.
Executed modes, durations and availability are recorded in
[compiler verification](koichiro-compiler-verification.md). This expands the source
frontend's partial goals; constructed-KIR backend capabilities are unchanged.

[Array algorithms](cpp-array-callback-inference.md) also provide operand evidence to named generic callbacks; their results are derived after specialization rather than guessed from the desired output type.
