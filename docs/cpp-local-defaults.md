# Default arguments on local arrows

Local arrows can declare trailing default arguments. A direct call through the
original `const` binding, an immutable alias, or an immediate invocation of the
arrow can omit those arguments.

```ts
function result(): int64 {
  const add = (a: int64, b: int64 = a + 2): int64 => a + b;
  assert(add(3) == 8);
  assert(add(3, 10) == 13);
  return ((value: int64 = 7): int64 => value)();
}
```

Missing arguments are initialized left to right in the existing generated
default adapter. Defaults may refer to earlier parameters and module functions.
They are evaluated on each omitted-argument call, not when the arrow is created.
Explicitly supplied arguments bypass their defaults, including any traps in
those default expressions. Required parameters cannot follow optional ones.
Forward/self references, type mismatches and excess arguments are rejected.

Scalar, string and fixed-array defaults use the same value semantics as named
function defaults. Void arrows also support direct omitted-argument calls.
Owning string defaults retain the hosted memory policy and automatic cleanup.

Defaults are declaration metadata, not part of a function-pointer signature.
[Immutable alias chains](cpp-default-aliases.md) retain a checked source
function's default adapters, including direct/parenthesized calls, named
functions, generic arguments and module references. Both `const copy = add;
copy(3)` and `(copy)(3)` use `add`'s default for `b`. Mutable bindings,
callback parameters and selected/returned runtime pointers
still require every argument in their concrete signature.

[Known optional calls](cpp-optional-known-calls.md) can also omit defaults on
immutable arrows. [Saved captured callables](cpp-captured-optional-defaults.md)
retain them through scope-bound aliases, immediate arrows and saved value-method
references under the same immutable capture rules.
[Arrows inside generics](cpp-generic-optional-calls.md) retain their enclosing
type arguments, including parameters used only in a body or default.

## Immutable captures

Defaults and arrow bodies may refer to initialized outer `const` values under
the existing nonescaping capture rules:

```ts
function result(): int64 {
  const base = 10;
  const suffix = "!";
  const add = (a: int64 = base, b: int64 = a + base): int64 => a + b;
  const text = (value: string = suffix): string => value + suffix;
  assert(add() == 30);
  assert(text() == "!!");
  return ((value: int64 = base): int64 => value + base)();
}
```

The private target and its default adapters receive the same immutable capture
parameters. The adapter evaluates defaults in that environment, then forwards
both captures and explicit/defaulted arguments to the target. Later lexical
shadowing does not change the captured binding. String and fixed-array captures
remain owning/value parameters, not source-visible borrowed views.

Captured arrows may be immediately invoked or held in a scope-bound `const`
and called directly. Further scope-bound `const` aliases preserve the original
environment and default adapters. A captured arrow cannot be stored in a
container, returned or passed to a general callback parameter. The synchronous [fixed-array algorithms](cpp-array-algorithms.md)
accept it with explicit immutable environment parameters; they supply every
declared callback argument rather than invoking default adapters.
Initialized scope-bound callables can also be used from another capturing
arrow's body or default expressions. Their saved environments are flattened
into immutable value parameters, with the original target and defaults
preserved. For example:

```ts
function result(): int64 {
  const base = 10;
  const add = (value: int64 = base): int64 => base + value;
  const twice = (value: int64 = add()): int64 => add(value) + add(value);
  return twice();
}
```

Repeated references to the same saved value share an environment parameter,
not a mutable object or a reference-counted allocation. A lifted function is
limited to 64 captured value parameters after this deduplication; aggregate
shape and type-encoding limits still apply independently. Known bound targets
lower to direct calls, so direct use does not retain a runtime callable object.
Arrays and strings still have value-copy costs at call boundaries.

Direct mutable/uninitialized captures and mutation of captured value constants remain
rejected. Defaults do not relax those
lifetime restrictions or introduce user-managed memory. Local recursive
declarations and escaping captured closures are not added by this feature.

[Owning bound methods](cpp-borrowed-owner-captures.md) provide a separate
nonescaping capture profile. Their retained receivers are checked NoConsume
borrows rather than immutable value snapshots; defaults and nested wrappers
share that storage without creating a public function-pointer ABI.

Dedicated differential, rejection, trap and memory tests are recorded in
[compiler verification](koichiro-compiler-verification.md).
