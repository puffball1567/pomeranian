# Generic optional calls

Optional calls to statically known named generics use the same type inference,
explicit type arguments, declared type defaults, constraints and trailing value
defaults as ordinary calls. Fixed parameter lists and homogeneous rest
parameters are supported; see [direct optional source calls](cpp-optional-source-calls.md)
for rest packing and direct method invocation.

```ts
function visit<T extends comparable>(value: T, copy: T = value): void {
  assert(value == copy)
}

function empty<T = string>(values: Array<T> = []): Array<T> {
  return values
}

function result(): int64 {
  visit?.(42)
  visit<uint8>?.(255)
  empty?.()
  const saved = visit<int64>
  const alias = saved
  alias?.(42)
  return 42
}
```

The runnable [example](../examples/generic-optional-calls.kirsrc) also includes
a captured arrow inside a generic function. An optional call is a void
operation, even if the function returns an owning
value. Its discarded result is destroyed automatically.

## Selection and evaluation

No type is guessed from the optional expression's surrounding result context.
Ordinary argument inference runs first; remaining declared type defaults fill
missing evidence. Explicit partial argument lists follow ordinary-call rules:
their omitted type arguments must have declared defaults. Type constraints,
literal ranges, required values and exact argument types are checked normally.

Immutable aliases keep the selected declaration and its type arguments,
including parameters used only in the body or a default. A later variable with
the original function's name does not retarget the saved alias. Relative named
imports and namespace re-exports retain the defining generic.

Supplied expressions are evaluated once, in order. Existing checked adapters
then initialize missing trailing values left to right. Creating an alias does
not evaluate defaults. Supplying a value skips its default expression.

## Arrows inside generics

Scope-bound captured arrows, their aliases, nested saved-callable calls and
immediate arrows retain enclosing type arguments when optional calls omit
defaults:

```ts
function notify<T extends comparable>(value: T): void {
  const saved = value
  const visit = (v: T = saved): void => { assert(v == saved) }
  const alias = visit
  alias?.();
  ((v: T = saved): void => { assert(v == saved) })?.()
}
```

Enclosing parameters used only in an arrow body still travel with its lifted
function and adapters. Immutable record, owning-array and Map environments
retain ordinary value-copy semantics and automatic cleanup.

## Limits and representation

This is checked source identity, not runtime discovery of generic defaults.
Mutable bindings, nullable callback parameters and selected/returned/getter
pointers still require their complete concrete signature. A null runtime
callee continues to suppress its arguments.

Rest function values, generic overload groups, escaping/mutable captured
environments and unsupported owner/reference signatures remain rejected.
Local aliases do not accept a new explicit type argument list; specialize the
named function when creating the alias. [Generic static methods](cpp-static-generic-methods.md)
share the same optional-call resolution. Saved [generic instance methods](cpp-instance-generic-methods.md)
also retain their specialization and receiver. Generic classes and
native C++ template import are separate capabilities.

The selected ordinary target or default adapter must pass the existing
function-value signature checks. Already checked operands retain private
frontend wrappers until the ordinary optional-call check consumes them; those
wrappers do not enter serialized KIR. There is no new KIR opcode, heap closure
object, runtime type/default dictionary or manual memory interface.

Executed Go comparisons and native memory results are recorded in
[compiler verification](koichiro-compiler-verification.md).

[Direct optional source calls](cpp-optional-source-calls.md) also support method
and known rest invocations while preserving void optional-call semantics.
