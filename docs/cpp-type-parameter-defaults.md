# Default type arguments

Named generic functions can declare trailing type parameter defaults:

```ts
function empty<T = string>(): Array<T> { return []; }
function choose<T = int64, U = T>(value: U): U { return value; }
function collect<T = string>(...items: Array<T>): Array<T> { return items; }

function result(): int64 {
  const create = empty;                       // () => Array<string>
  const typed: () => Array<int16> = empty;    // context overrides string
  return choose<int64>(42) + len(create()) + len(typed()) + len(collect());
}
```

The [runnable example](../examples/type-parameter-defaults.kirsrc) returns 42.

## Selection rules

Explicit type arguments have priority. A partial explicit list fills its
remaining trailing parameters from declared defaults, from left to right.
For example, `choose<int16>(int16(42))` selects `T = int16` and `U = int16`.
If declared defaults cannot complete the list,
[partial required-parameter inference](cpp-partial-type-inference.md) can fill
remaining types from operands or a complete function-value context. Existing
fully resolved explicit/default selections retain their original types.

Without an explicit list, checked operand types determine as many parameters
as possible. Remaining parameters use defaults, including defaults derived
from earlier selections. For example, `choose(true)` selects `T = int64` and
`U = boolean`. A default does not coerce evidence into its own type:
`function id<T = uint8>(value: T): T` still infers `int64` for `id(300)`.
An incompatible inferred type violates its constraint rather than falling back.

Function references infer from a complete callback signature, including the
result, before using defaults. With no context, a bare reference can use
defaults for all otherwise unknown parameters. Function pointers retain their
full value arity; value-parameter defaults do not travel with them.

An empty rest pack, or a rest pack consisting only of empty literal spreads,
can use declared defaults when other fixed operands provide no evidence.
Typed nonempty/empty spreads keep their own element evidence. An ordinary array literal, including an empty one, needs a contextual type.
[Earlier checked operands](cpp-argument-context.md) can establish it for a later
argument. Otherwise explicitly supply the element type for an `Array<T>`
parameter or provide an already typed array.

## Declaration checks and representation

Required type parameters precede defaulted parameters. Defaults may reference
only earlier parameters, in direct, fixed-array, dynamic-array or supported
[constrained record positions](cpp-aggregate-generics.md):

```ts
function retain<T = int64, U = T, V = Array<U>>(values: V): V {
  return values;
}
function equal<T extends comparable = int64,
               U extends comparable = [2]T>(left: U, right: U): boolean {
  return left == right;
}
```

Every default must satisfy its constraint for every permitted earlier type.
An unconstrained `T` cannot be the default of `U extends integer`; a suitably
constrained `T` can. Invalid defaults reject even when their function is unused
or callers supply explicit overrides. Self/forward references, required
parameters following defaults and ownership/reference/capability defaults reject.

A default does not specialize the declaration's body at definition time. The
body still has to work for every type permitted by its constraints; for example,
`T = int64` does not make an untyped `return 0` valid for an unconstrained `T`.

Concrete supported records, callback types,
[scoped native enum values](cpp-enum-ordering.md) and transparent value aliases
can be defaults. Aliases resolve in the declaring source module; importing-file names
do not change a declaration's default. Dependent record defaults require a
recursive copy-value proof, independently check any declared comparability
constraint and preserve earlier-parameter ordering.
[Dependent callback defaults](cpp-generic-callbacks.md) can use earlier
constrained parameters in recursively checked value slots. Generic type
aliases/classes/methods and other unsupported container shapes remain
unavailable.

Resolution finishes in the frontend. KIR receives complete ordinary type
arguments and unchanged generic declarations. Source type defaults are not a
new KIR field or native public C++ template interface. Existing C++ templates,
concrete function-value adapters, value-parameter default adapters and automatic
value ownership handle execution. No runtime type dictionary, erased callable
allocation or user memory-management operation is added.

Direct-call result-context inference and unresolved-generic freestanding output
remain unsupported. Source publication and concrete native C++/C wrappers keep
their existing boundary.

## Verification

`TestCPPFrontendTypeParameterDefaults` checks stable KIR transport and emission,
then compares twelve scalar/string families over 96 inputs with handwritten Go.
Complete results include two scalar values, a fixed pair, ten dynamic arrays,
equality/NaN behavior and wrapping integer sums. Namespace/default publications,
partial explicit lists, chained defaults, inference precedence, callbacks,
empty rest packs/spreads, value defaults and recursion compose in one graph.
A separately compiled C++ client checks C++/C exports, declaring-file aliases,
owned record copies and an escaping scalar callback.

The compiler memory suite covers eight valid graphs and twenty-three invalid
declaration/call inputs. Koichiro precedes native compilation; ASan/UBSan and full
Valgrind check generated programs and compiler success/rejection paths. LSan
requires a working independent positive control. Executed modes, durations and
availability are recorded in [compiler verification](koichiro-compiler-verification.md).

Dependent structural record defaults may also contain [owning-array and
function fields](cpp-copy-records.md) under a recursive copy proof. Such a
default does not satisfy `comparable` and does not change universal-body bounds.
