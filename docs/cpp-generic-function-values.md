# Concrete generic function values

At a concrete use site, a named generic function becomes a capture-free
function value with concrete type arguments. Supply explicit type arguments
or a complete callback type:

```ts
function copy<T>(value: T): T { return value; }
function apply(callback: (value: int64) => int64, value: int64): int64 {
  return callback(value);
}
function result(): int64 {
  const explicit = copy<int64>;
  const inferred: (value: int64) => int64 = copy;
  return apply(copy, inferred(explicit(42)));
}
```

The runnable [example](../examples/generic-function-values.kirsrc) returns 42.
With an existing Koichiro-checked frontend, generate an executable C++ source:

```sh
go run -buildvcs=false ./tools/pomec -frontend <checked-frontend> -executable examples/generic-function-values.kirsrc
```

[Partial explicit prefixes](cpp-partial-type-inference.md) can leave required
type arguments for the complete callback context to determine. Callback
context includes both parameters and result. For example,
`const empty: () => Array<string> = makeEmpty` can infer `T` for a declaration
`function makeEmpty<T>(): Array<T> { return []; }`. Every declared type parameter
needs evidence or a [declared type default](cpp-type-parameter-defaults.md).
Without either, explicit arguments are required. This inference
rule applies to function references. Ordinary direct calls continue to infer
from supplied operands, without guessing from the result or default values.

[Generic callback APIs](cpp-generic-callbacks.md) can receive, return and invoke
callbacks with constrained symbolic slot types. Inside those declarations,
[scoped function references](cpp-symbolic-function-references.md) can also use
declared, provably copyable enclosing type parameters. Native instantiation
produces the concrete function-pointer specialization.

Concrete references compose with named/default/namespace imports, returned
callbacks, callback arrays and records, optional invocation, null coalescing
and existing constrained generic operations. Fixed and dynamic array parameters
and results retain ordinary value-copy behavior. Use an explicit concrete
reference in collection operations that do not supply a contextual callback
signature, for example `map(values, copy<string>)`.

## Representation and ownership

KIR retains the defining function identity and concrete `TypeArguments` on its
existing `function-ref` expression. Transport does not create a second generic
definition or discard the specialization.

C++ emits a capture-free lambda convertible to the concrete function pointer.
Its parameters own independent value snapshots. A generic read-borrow parameter
borrows only that invocation's snapshot; value/consuming parameters receive the
snapshot by move. The result remains an ordinary concrete owned value. This
adapts the generic function's internal parameter contract to the callback's
value ABI without exposing a reference to caller storage.

There is no `std::function`, closure allocation, runtime type dictionary or user
memory-management operation. Copies required by ordinary value semantics can
still allocate storage for owning strings and arrays. Inlining, copy removal,
code size and throughput remain compiler decisions and measurement concerns.

## Limits

- Arbitrary runtime function pointers have their full concrete arity. Defaults
  do not travel with a pointer. [Immutable source aliases](cpp-default-aliases.md)
  can retain checked default provenance separately, including
  [generic optional calls](cpp-generic-optional-calls.md).
- Undeclared or unproved parameters, missing inference evidence without a
  declared fallback and conflicting contexts reject before native compilation.
- Type arguments must be supported copyable values, with caller-scope proofs
  for symbolic specializations. Owner/reference,
  task/channel/shared/native-handle and other capability specializations reject,
  including unused capability parameters.
- Generic rest function values, explicit new generic parameter lists on local arrows/extension methods, generic overload groups,
  mutable-borrow callback adaptation and foreign callback ABI contracts remain
  unsupported. A direct generic rest call is a separate supported operation.
  [Anonymous functions inside named generics](cpp-generic-arrows.md) inherit
  existing type parameters without declaring new ones.
- A generic reference does not enable a throwing generic body or the unresolved
  generic freestanding profile. Scalar concrete wrappers remain the C ABI
  boundary; source generic publication creates no native public template API.
- Independent evaluation of two function-reference expressions does not promise
  native pointer identity. Use callbacks for invocation, rather than assuming
  addresses identify generic declarations.

## Verification

`TestCPPFrontendGenericFunctionValues` checks KIR transport before running its
native workloads. Twelve scalar/string families across 96 inputs compare full
scalar values, fixed and dynamic arrays, floating payload bits, equality/NaN
behavior and owning NUL/non-ASCII bytes with handwritten Go. A separately
compiled C++ client calls C++ and C exports, checking aggregate copy isolation
and an escaping returned scalar callback. Compiler success/rejection inputs cover explicit/contextual inference,
constraints, arity, scope and resource guards.

Koichiro precedes C++ compilation. Native and compiler workloads use ASan/UBSan and
full Valgrind; LSan requires its independent leak control to work. Availability,
executed modes and measured results are recorded in
[compiler verification](koichiro-compiler-verification.md). These tests expand
partial generic/function goals without changing the frozen checklist's status
counts or claiming all C++ templates are supported.

[Array callback inference](cpp-array-callback-inference.md) specializes named generic callbacks from fixed/owning input elements, index positions and reduction seeds without requiring a complete result annotation.
