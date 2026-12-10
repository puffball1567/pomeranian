# Generic instance methods

Nongeneric source value classes can declare generic instance methods. Direct
dot and string-literal calls support ordinary generic constraints, inference,
explicit/partial type lists, type defaults, trailing value defaults and
recursion. The receiver retains the existing read-only by-value policy.

```ts
class Reader {
  base: int64
  copy<T>(value: T, other: T = value): T {
    return other
  }
  read<Z extends integer = uint16>(value: int64 = this.base): int64 {
    const width = sizeOf<Z>()
    return value
  }
}

function result(): int64 {
  let reader = new Reader(42)
  const copy = reader.copy<int64>
  const alias = copy
  alias?.(7)
  const read = reader.read
  reader.base = 0
  return read() // The saved receiver still contains 42.
}
```

The [runnable example](../examples/instance-generic-methods.kirsrc) returns 42.

## Saved specialization and receiver snapshots

A scope-bound `const` method reference freezes an independent receiver value.
Its arrays and Maps retain independent value storage. Updating the original
object does not change the saved method or the defaults evaluated in that saved
receiver. Creating a reference does not evaluate value-default expressions.

Specialize with explicit type arguments, a complete function annotation, or
declared type defaults. The annotation contains only explicit parameters and
the result; it excludes the receiver. For example:

```ts
const copy: (value: int64, other: int64) => int64 = reader.copy
```

Missing inference evidence without a declared type default rejects normally.
Checked immutable aliases preserve the specialization and saved environment,
including through nested arrows inside named generics. Later explicit type
arguments cannot specialize the local alias again.

Supplied operands run once in order, and omitted defaults then initialize
left to right in the existing adapter. A computed receiver is evaluated before
its explicit arguments. An owning result discarded by an optional call is
destroyed automatically. Value copies retain their ordinary allocation costs.

[Direct rest methods](cpp-rest-methods.md) also support generic parameters; they
retain their separate function-value and optional-call restriction.

## Boundaries

Only the method is generic; the class layout is not parameterized. Class-level
generics, generic getters and
arbitrary escaping/mutable receiver environments remain
separate work. `this` and its descendant fields remain read-only inside a
method. A static class qualifier cannot invoke an instance method.

[Immediate array callbacks](cpp-method-overload-inference.md) can select generic
method overload groups from exact receiver/operand evidence. General ordinary
same-receiver generic group calls and saved overloaded method values retain
their separate restrictions.

Save a method in `const` before optional invocation. Direct optional member
expressions are not added by this feature. Returning a bound method, putting it
in a container, or passing it to an arbitrary callback still requires lifetime
support outside this nonescaping profile. Existing synchronous algorithms keep
their supported capture rules.

Getters and function-valued record fields do not acquire a new generic argument
list. Invalid type arguments on those expressions, nongeneric methods or bound
aliases reject rather than being silently dropped. Existing function-value
ownership and copyability checks still validate specializations.

Private ordinary generic functions and explicit receiver/environment values
represent these methods in KIR. No new KIR opcode, runtime type/default
dictionary, heap closure object, changed class ABI or user release operation is
introduced. Test results are recorded in
[compiler verification](koichiro-compiler-verification.md).

[Generic extension methods](cpp-generic-extensions.md) also infer type arguments
from explicit `this` receiver patterns outside a class.
