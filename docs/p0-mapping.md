# P0 Go-to-Nim mapping

This note defines the source mapping implemented by the private P0 compiler.
The Go parser and type checker remain authoritative: Nim is emitted only after
the complete root package and every imported package pass the P0 audit.

## Package loading and names

- The input is one package contained in a Go module. Imports must resolve below
  the same module root and every imported package must independently pass P0.
- Standard-library, external, dot, and blank imports are rejected at their
  source span. Build tags and assembly files are also rejected.
- Dependencies are emitted before their importers into one private Nim module.
  Go package initialization functions execute once in dependency order. A
  `main.main` function is invoked only when the root Go package is `main`.
- Qualified calls may target an imported P0 function or an accepted imported
  type conversion. Imported constants, fields, and direct value methods retain
  their type-checked object identity across lowering.
- Generated Nim identifiers encode the exact Go spelling. Dependency-level
  names also include a stable package-path hash, and methods include their
  receiver type. This prevents collisions from Nim's style-insensitive names
  and from methods with the same Go spelling on different defined types.

## Types and declarations

| Go P0 source | Generated Nim 2.2 source |
| --- | --- |
| `bool`, `string` | `bool`, ARC-managed `string` |
| `int8` through `int64` | the same fixed-width signed type |
| `uint8` through `uint64`, `byte` | the same fixed-width unsigned type; `byte` maps to `uint8` |
| `float32`, `float64` | `float32`, `float64` |
| `[N]T` | `array[N, T]` with value-copy semantics |
| named struct | Nim `object` with mapped value fields |
| anonymous struct | a named-field Nim tuple used as a value |
| defined scalar or alias | a private Nim alias; Go's distinct-type checks are completed before emission |
| `const`, constant-initialized package `var` | Nim `const` and `var` |
| function or value-receiver method | Nim `proc`; all procedures receive forward declarations for recursion |
| multiple results | a named-field Nim tuple |

Local variables and named results receive explicit mapped types and Go zero
values. Struct and array assignment therefore remains value-copying. Pointers,
slices, reference-bearing values, and implicit ownership are never introduced
by P0.

## Expressions and evaluation

Literals, identifiers, fields, array indexes, scalar conversions, direct
function calls, and direct value-method calls map to their Nim equivalents.
Fixed-array composite literals support explicit and inferred lengths,
positional and constant-keyed elements, nesting, empty arrays, and Go zero
filling for omitted elements. They lower to complete Nim array values so array
assignment, comparison, and switch cases preserve value semantics.
String `+` maps to Nim `&`; integer `/` and `%` map to `div` and `mod`; logical
operators map to short-circuit `and` and `or`; bitwise operators map to Nim's
integer `and`, `or`, `xor`, and `not`.
Two-index string slicing uses Go byte offsets, not rune positions. It copies raw
bytes after explicit bounds checks, including invalid or partial UTF-8, and
evaluates the source, low, and high operands once in source order. Omitted
bounds are resolved inside helpers so the source expression is not repeated.
Strict targets reject dynamic string slicing until the profile schema provides
a maximum input/result byte length.
String indexing likewise uses byte offsets and returns `uint8`, never a Nim
character or decoded rune. It checks negative and upper bounds before reading,
preserves source-before-index evaluation, performs no allocation, and has a
constant strict-target work charge.
`len(string)` returns the stored byte length in O(1), including for invalid
UTF-8 and defined string types. The source expression is evaluated once; no
decoder, copy, or result allocation is involved, so strict targets use a fixed
work charge.
Rune literals are emitted as their exact Go integer constant values rather than
as Nim `char` values. This preserves ASCII, escape, non-ASCII, and maximum
Unicode-scalar forms, including use in constants, defined `int32`-based types,
and constant arithmetic, without adding runtime decoding or allocation.
Within constant declarations, `iota` is resolved by Go type checking before
emission. Sequential values, omitted expression lists, blank identifiers,
multiple names, constant arithmetic, accepted defined integer types, and the
reset at each new constant declaration therefore emit as exact typed Nim
constants without a runtime counter.
Conversion from an accepted fixed-width signed, unsigned, or defined integer
to `string` or a defined string type emits exactly one UTF-8 code point, not a
decimal representation. Negative values, surrogate code points, and values
above `U+10FFFF` become `U+FFFD`, matching Go. Constant forms fold to string
literals. Hosted dynamic forms evaluate their source once and allocate at most
four ARC-managed bytes; strict targets reject those dynamic forms until string
results are backed by the fixed arena.

Predeclared `min` and `max` lower to typed comparison helpers for accepted
ordered fixed-width numbers, strings, and their accepted defined types.
Arguments retain Go's left-to-right, exactly-once evaluation. Floating-point
helpers propagate NaN and preserve Go's negative-zero rule for `min` and
positive-zero rule for `max`. Strict target profiles account for every numeric
comparison; string forms are rejected until the target provides a static
comparison-length bound.

Generated code disables Nim overflow and range conversion checks so fixed-width
integer arithmetic and narrowing conversions follow the already type-checked
Go operations. Shift helpers preserve Go's zero result when the count is at
least the operand width and reject a negative runtime count. Signed right shift
remains arithmetic.

Assignment right-hand sides are stored in temporaries before mutation. Indexes
and other left-hand-side operands are evaluated once, from left to right,
before those right-hand sides. Multi-result calls are similarly evaluated once
before their tuple fields are assigned. These lowerings preserve Go evaluation
order and simultaneous-assignment behavior. Compound assignment evaluates its
left-hand side once and applies the corresponding accepted scalar operator.
Increment and decrement statements use the same single-evaluation rule,
including indexed targets.

## Statements and control flow

Local `var` and `const`, assignment, return, `if`, and `for` lower directly to
scoped Nim statements. A Go `for` becomes a labeled Nim block containing a
`while`, with a separate named block around each iteration body. Its post
statement follows that per-iteration block. An unlabeled `continue` emits the
post before continuing the current Nim loop; a labeled continue exits the
selected outer iteration block and then reaches that outer loop's post exactly
once. `break` targets the generated whole-loop block.

Value `switch` lowers to a labeled Nim block. The optional initializer remains
scoped to that block, the tag is stored exactly once, and case expressions are
tested in source order with short-circuit evaluation. Expressionless switches,
multiple expressions per case, a `default` clause at any position, explicit
`break`, and lexical `fallthrough` are supported for accepted comparable
values. A shared break-target stack preserves Go's innermost loop-or-switch
rule while `continue` still targets the innermost loop and executes its post
statement. Strict target profiles conservatively charge every case comparison
and every clause body, which bounds any possible fallthrough chain.

A Go label directly attached to an accepted `for`, `range`, or expression
`switch` may be the target of `break Label`. A label on `for` or `range` may
also be the target of `continue Label`, including from nested loops and
switches. The type checker's label object is mapped to separate whole-control
and per-iteration Nim block targets, avoiding text-only target lookup. `goto`
and labels on other statements remain explicit source errors.

Fixed-array `range` evaluates its source once, copies an array value before the
first iteration, and reads values from that snapshot. A pointer-to-array range
is a P1 operation and instead reads its live backing storage. P0 currently
requires a blank source-level index because Go assigns it machine type `int`;
no-variable and blank-index/value forms, zero-length arrays, `break`, and
`continue` are supported. Value variables may be declared by `:=` or assigned
to an existing identifier by `=`. Strict targets derive the exact iteration
bound from the compile-time array length.

String `range` uses a generated UTF-8 decoder rather than Nim's native text
iteration. It emits the same Unicode scalar values as Go and yields `RuneError`
once for each invalid input byte. The expression is evaluated once; blank-index
`:=`, `=`, and no-variable forms are supported. Strict targets accept constant
strings with an exact rune-count bound and reject dynamic strings until the
target schema provides a maximum UTF-8 byte length.

## Diagnostics and artifacts

Unsupported input stops before emission and produces a file, line, column, and
actionable P0 reason. There is no approximate fallback.

`CompileDir` is an internal compiler entry point that returns readable Nim and
a JSON profile report. `BuildDir` is the internal build gate: it writes those
two artifacts and invokes Nim with `--mm:arc` using the selected C or C++
backend. The report records source files, imported packages, accepted mappings,
the enforced rejection boundary, ownership edges (empty in P0), target
versions, and the selected native backend.
