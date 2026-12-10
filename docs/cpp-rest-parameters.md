# Rest parameters and spread calls

Named source functions can collect homogeneous trailing arguments into an
automatically owned `Array<T>` parameter:

```ts
function sum(initial: int64, ...values: Array<int64>): int64 {
  let total = initial
  for (let i: int64 = 0; i < len(values); i++) {
    total += arrayRead(values, i).value
  }
  return total
}

function result(): int64 {
  const items: Array<int64> = [20, 21]
  return sum(0, ...items, 1)
}
```

`sum(0)` supplies an empty rest array. Individual arguments and spread arrays
can be mixed in the rest portion, including multiple or empty spreads.
Arguments evaluate once in source order: fixed arguments first, followed by
rest arguments and the contents of spread-producing expressions. Spread does
not re-evaluate its source for each element.

The rest parameter has ordinary owning-array value semantics. Reassigning or
extending it leaves the caller's array unchanged. It can be returned, inspected
with `arrayRead`, and forwarded to another rest function using `...values`.
Recursive calls and named imports from source modules preserve this behavior.

## Types and limits

- The final parameter must be a named `Array<T>`; scalar, string and concrete
  value-aggregate element types accepted by ordinary dynamic arrays are supported.
- Fixed arguments must be supplied individually. Spread is accepted only in
  the rest portion, and its source must have exactly the rest array's type.
- A call accepts at most 64 rest argument segments. A spread array counts as
  one argument segment regardless of its runtime length. Dynamic-array literal
  lowering also enforces its existing 64 concatenation-segment limit.
- Rest functions accept at most 64 declared parameters, including fixed ones.
- Rest functions use named direct calls, including
  [ordinary non-generic overload groups](cpp-rest-overloads.md). Generic-overloaded,
  arrow rest declarations, rest function
  values, and native C/C++ rest exports are rejected.
- Source-module exports can be imported and called inside the same compiled
  program. A scalar native-library wrapper can call a private rest function.

## Defaulted fixed parameters

```ts
function words(head: string = "head", tail: string = head,
               ...values: Array<string>): Array<string> {
  return [head, tail, ...values]
}

function result(): int64 {
  const extra: Array<string> = ["extra"]
  const defaults = words()                 // ["head", "head"]
  const partial = words("custom")         // ["custom", "custom"]
  const full = words("a", "b", ...extra)  // ["a", "b", "extra"]
  return defaults.length + partial.length + full.length
}
```

Required fixed parameters must precede defaulted ones. A call may omit a suffix
of defaulted fixed parameters; then the rest array is empty. Missing defaults
evaluate once, in declaration order, after supplied arguments. They can use
earlier fixed parameters and definition-site module declarations, not later
parameters or call-site locals. Explicit values skip their defaults entirely.
Whole-record parameter patterns, callback defaults, recursion and automatic
owner borrow/consume use the existing ordinary default-parameter rules.

To pass rest values or spreads, supply every fixed parameter first. Spread does
not fill fixed slots, even if its runtime length would fit; `undefined` is not
an omission marker. For the example above, `words("a", ...extra)` is rejected.
The final rest parameter itself cannot have a default. Generic defaults use
the universally checked rules described below.

The compiler creates private fixed-arity adapters for calls with an omitted
fixed suffix.
They initialize missing fixed values and a typed empty rest array before
calling the original implementation. Imported ordinary source functions retain
their declaration-site defaults. Native C++/C APIs may call private helpers
through ordinary scalar wrappers; this does not publish an optional/variadic ABI.

## Generic default parameters

Private named generic functions can have defaults, including functions with
rest parameters:

```ts
function withFallback<T>(head: T, tail: T = head,
                         ...values: Array<T>): Array<T> {
  return [head, tail, ...values]
}

function emptyValues<T>(values: Array<T> = []): Array<T> {
  return values
}

function result(): int64 {
  const words = withFallback("head")
  const narrow = withFallback<uint8>(7)
  const empty = emptyValues<string>()
  return words.length + narrow.length + empty.length
}
```

Each private adapter preserves every type parameter and constraint, including
parameters absent from its supplied value arguments. Explicit generic calls,
inferred calls, constrained forwarding, multiple parameters, generic factories
in default expressions, recursion and private helpers behind ordinary source
module/native scalar exports retain normal typed KIR/C++ template behavior.
Defaults may copy earlier typed `T` values, construct `T[N]` from typed elements,
initialize an empty `Array<T>`, or use concrete typed parameters and initializers.

Inference uses supplied arguments only. `emptyValues()` has no evidence for
`T`, even with an annotated result; use `emptyValues<string>()`. Defaults are
checked for the whole generic declaration, not reinterpreted separately for
each caller. An untyped `value: T = 0` is therefore rejected even if one call
supplies `T = int64`; a typed earlier argument or concrete `int64` default is
needed. Existing owner/reference specialization and nested-container restrictions
remain in force. Generic public/member APIs, first-class unspecialized generics
and the unresolved-generic freestanding core are not enabled by this feature.
Discarding an unconstrained `T`-valued call also retains its existing restriction;
use a typed binding, a return value or a void helper instead. These are value
parameter defaults. [Default type arguments](cpp-type-parameter-defaults.md),
such as `<T = int64>`, are also supported.

## Generic rest functions

```ts
function collect<T>(...values: Array<T>): Array<T> {
  return values
}

function prepend<T>(head: T, ...values: Array<T>): Array<T> {
  return collect(head, ...values)
}

function result(): int64 {
  const words: Array<string> = ["first", "second"]
  const copied = collect(...[], ...words)
  const empty = collect<string>()
  const one = prepend(uint8(7))
  const narrow = collect<uint8>(0, 255, ...[], 1)
  return copied.length + empty.length + one.length + narrow.length
}
```

Explicit type arguments supply the usual literal context, including empty
arrays and narrow integers. Without them, fixed arguments are checked first;
an inferred fixed `T` supplies the rest element context. Otherwise the first
nonempty rest argument or spread establishes an exact element type. A typed
empty `Array<T>` still supplies type evidence; a literal `...[]` does not.
Nonempty literal spreads receive dynamic-array context rather than becoming
fixed arrays. Unconstrained empty calls such as `collect()` and
`collect(...[])` need explicit type arguments; result annotations do not infer
them. Argument types must match exactly; there is no C++ conversion ranking or
JavaScript coercion.

Generic forwarding, recursion, multiple type parameters and existing integer/
comparable constraints compose with rest calls. Value-aggregate specializations
remain limited to concrete copyable dynamic-array elements. Nested dynamic
containers, owners, references and callbacks are not admitted by inference.
The same source order and independent owning values apply to generic and
nongeneric rest calls. Generic helpers can remain private behind ordinary
source-module exports or scalar C++/C exports. [Named generic source publication](cpp-module-generics.md)
also preserves private template bodies; native public C++/C APIs still require
concrete wrappers.

The frontend packages trailing values into a typed dynamic-array expression
before KIR validation. KIR receives a normal function call with fixed parameter
count; no C/C++ ellipsis or target-native variadic ABI is introduced. Hosted
allocation follows the existing dynamic-array policy. Freestanding execution
requires a future bounded rest-storage implementation.

The source differential tests compare generated C++ with handwritten Go
variadic functions and explicit slice copies. Native trace fixtures check
evaluation order, and limit/type tests require normal diagnostics without KIR
output. Executed tool results are recorded in
[compiler verification](koichiro-compiler-verification.md).

[Source static and instance methods](cpp-rest-methods.md) also support direct
rest calls, including generic/default parameters and exact nongeneric overloads.

[Explicit constructors and nongeneric extension methods](cpp-rest-construction.md)
also accept rest packs, defaulted fixed parameters and exact overloads.
