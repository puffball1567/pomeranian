# Default arguments through immutable function aliases

A checked source function's trailing defaults survive immutable `const` alias
chains. This applies to named functions, local arrows, exact overloads selected
by a callback annotation, named/namespace module references and supported
generic specializations. Direct and parenthesized calls can omit the same
arguments as the original declaration.

```ts
function total(first: int64 = 20, second: int64 = first + 2): int64 {
  return first + second
}

function result(): int64 {
  const original = total
  const alias = original
  {
    const total = 0
    return (alias)()
  }
}
```

The [executable example](../examples/default-aliases.kirsrc) returns 42. The
later local `total` does not replace the function selected when `original` was
initialized. A generated default adapter also keeps its resolved callee when a
parameter has the same source name as that function.

## Evaluation and type information

Creating an alias does not evaluate default expressions. At an omitted-argument
invocation, supplied arguments are evaluated first and missing trailing values
are initialized left to right by the existing default adapter. Defaults can
depend on earlier parameters. Supplying a value skips its default expression.
Void calls follow the same ordering and release rules.

Aliases retain checked function identity and the selected lexical type
arguments; they do not ask the runtime function pointer to recover defaults.
Outer type defaults and parameters used only in a body remain attached to the
correct specialization. Existing callback annotations still describe the full
required pointer signature rather than adding a new optional-parameter type.

Initialized immutable aliases can also be used from the body or default of a
supported scope-bound anonymous function. A known default target is retained as
a compiler-only callable identity; captured values keep the existing immutable
snapshot rules. Parenthesized calls through such captured aliases retain their
environment before explicit/defaulted arguments. No heap closure object,
shared mutable environment, user release operation or new KIR opcode is added.

Scalar, string, fixed/owning array and copy-record values use the existing
callable value profile. Results keep ordinary independent ownership; copying
or changing a returned array does not change a saved source. Hosted storage
and ordinary value-copy costs remain relevant. Resource/reference signatures
and unproved generic arguments do not become valid just because defaults are
available.

## Boundary of the proof

Default provenance is retained only for a checked source function reference or
an initialized immutable alias carrying that same identity. Mutable bindings,
arbitrary callback parameters, selected/coalesced runtime pointers, containers,
getter/returned function values still need every
argument in their runtime signature. These expressions can still be used with
their complete argument list. Rest function values retain their existing
restriction; direct named rest calls are a separate operation.

[Optional known calls](cpp-optional-known-calls.md) also retain defaults for
fixed-arity immutable identities, including
[generic specializations](cpp-generic-optional-calls.md).
[Saved captured callables](cpp-captured-optional-defaults.md) preserve their
immutable environments and value-method receiver snapshots through optional
default calls. Other optional invocations continue to require their full runtime signature.

Wrong annotations, missing required operands, excess operands, local explicit
type arguments and temporal-dead-zone reads reject normally. An alias cannot
be used to retarget a checked call through a later lexical shadow. General
escaping/mutable captures and foreign callback default contracts remain outside
this scope.

## Verification

`TestCPPFrontendDefaultAliases` compares 512 input pairs across twelve scalar,
boolean, floating and string families with handwritten Go. Each case observes
five complete owning arrays, twelve complete fixed rows and four scalar
values through local/named/generic aliases, nested callbacks, module re-exports,
phantom type arguments, empty overrides and independent owning changes. Exact
NaN payload/sign, signed-zero bits and all string bytes are retained.

Separate effect cases compare six values and traces for 128 repeated
signed-boundary/omission rows, including lexical shadows, a same-named
parameter, nested aliases and void calls. Six accepted and sixteen normally
rejected compiler inputs exercise both ordinary diagnostics and native memory
checks. Actual run modes, regressions and results are recorded in
[compiler verification](koichiro-compiler-verification.md).
