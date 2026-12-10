# Composite generic arguments and dependent record defaults

A fixed array or structural record containing constrained parameters can be
passed as a whole value to another `comparable` generic function. The compiler
recursively proves every stored field or element comparable. The proof is
used by constrained generic calls and aggregate equality. Record signatures
use a separate [recursive copy proof](cpp-copy-records.md).

```ts
function copy<V extends comparable>(value: V): V {
  return value
}

function wrap<T extends comparable>(value: T): { value: T } {
  return copy({ value: value })
}
```

The inner call instantiates `V` with `{ value: T }`, while `T` is still a
parameter of `wrap`. Nested fixed arrays and records follow the same rule.
Integer, signed/unsigned integer, numeric, floating, ordered and comparable
constraints provide the leaf proof. An unconstrained leaf, resource owner,
reference, callback or dynamic container does not. Empty arrays still require
that proof; zero elements do not grant a new capability.

## Dependent record defaults

Type parameter defaults may include structural records containing earlier
parameters with sufficient constraints:

```ts
function empty<T extends comparable,
               U extends comparable = { value: T }>(seed: T): Array<U> {
  return []
}

function relay<T extends comparable>(value: T): T {
  const values = append(empty(value), wrap(value))
  return arrayRead(values, 0).value.value
}
```

The omitted `U` becomes `{ value: T }` inside `relay`; a concrete caller later
instantiates both levels. Fixed arrays and nested records may occur in the
default, and defaults may form an earlier-parameter chain:

```ts
function layers<T extends comparable,
                U extends comparable = { value: T },
                V extends comparable = { inner: U, pair: [2]T }>(seed: T): Array<V> {
  return []
}
```

Argument evidence and explicit type arguments retain precedence over defaults.
For example, `empty<int64, boolean>(0)` returns `Array<boolean>`; the default
record does not override that explicit selection. Partially supplied type
arguments and concrete function-value specializations also resolve the
remaining defaults. Source imports/re-exports retain definition-site types.
Explicit arguments may use inline record types, for example
`empty<int64, { other: int64 }>` as a concrete function value. Type-argument
lookahead tracks record, function and array delimiters, including record-field
semicolons and array extents containing comparisons; ordinary relational and
logical expressions keep their existing parsing.

Every default is checked in its declaration, including unused functions and
declarations whose current callers supply overrides. Self/forward references,
insufficient constraints and resource-bearing symbolic records reject. A
symbolic record default uses the recursive copy-value profile, including
owning-array and callback fields when all symbolic leaves have sufficient
bounds. These fields do not satisfy a comparable constraint. Previously supported
concrete callback/record defaults keep their own accepted scope. Generic type
aliases and generic record declarations remain separate work.
[Dependent callback defaults](cpp-generic-callbacks.md) use their own recursive
copyable-slot checks, including supported nested record fields.

## Representation and verification

The frontend resolves defaults to ordinary complete KIR type arguments.
KIR independently checks composite constraints against the caller's bounds.
There is no new opcode, default-type metadata, runtime type dictionary,
boundary conversion object or memory-management mode. Existing C++ record
template families make generic and concrete representations identical.
Ordinary value copies and automatic container/string lifetimes remain in
effect.

Owning arrays can store these symbolic value records and fixed arrays. Shape
recognition is separate from safety checking: KIR inspects function signatures,
local declaration types, expressions, callback signatures and type arguments
against the enclosing bounds. An aggregate element containing an unknown
parameter rejects even in an unused function or empty array. Direct element
parameters keep their previous substitution policy. The concrete storage
profile also admits [nested owning containers and capture-free function
fields](cpp-nested-owning-arrays.md) under copy proofs. Complex leaves, owners,
references and other capabilities remain excluded.

`TestCPPFrontendAggregateGenerics` compares 1,280 input pairs across twelve
integer, boolean, floating and string types with handwritten generic Go.
Each type exposes 23 complete values and four equality flags; each input
also checks explicit override results. It covers whole-record/array forwarding,
conditional selection, copies, empty-array equality, chained record defaults,
owning arrays, concrete callbacks and source re-exports. Float copies retain
exact payload/sign bits, and strings retain every byte. Sixteen additional
effect rows check trace `132453` with six calls on reached paths and zero
calls on unreached paths. Compiler memory and related regression results are
recorded in [compiler verification](koichiro-compiler-verification.md).

The [standalone example](../examples/aggregate-generics.kirsrc) combines symbolic
record forwarding and an omitted dependent record type argument.
The same parent also checks eighteen independent type-candidate token streams
under the native memory modes before building the full frontend.
