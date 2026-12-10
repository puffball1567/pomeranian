# Generic static methods

Source classes can declare generic static methods. They use the same type
parameters, constraints, type defaults, argument inference and trailing value
defaults as ordinary named generics.

```ts
class Algorithms {
  static pair<T>(head: T, tail: T = head): Array<T> {
    return [head, tail]
  }
  static visit<T extends comparable>(value: T, copy: T = value): void {
    assert(value == copy)
  }
  static empty<T = string>(values: Array<T> = []): Array<T> {
    return values
  }
}

function result(): int64 {
  type Local = Algorithms
  const pair = Local.pair<int64>(20, 22)
  const saved = Local["visit"]<uint8>
  saved?.(255)
  Local.visit?.(42)
  Local.empty?.()
  return arrayRead(pair, 0).value + arrayRead(pair, 1).value
}
```

The [runnable example](../examples/static-generic-methods.kirsrc) returns 42.

## Qualification, defaults and function references

Dot and string-literal keys accept inferred, explicit and partial type
arguments. Partial lists follow ordinary generic rules: omitted type arguments
need declared defaults. Recursive calls preserve their explicit type arguments.
Class aliases, including lexical aliases inside a generic method, retain the
same statically selected target.

A specialized reference such as `Algorithms.pair<int64>` can be saved in a
scope-bound `const`. A complete function annotation can instead infer its
specialization. Immutable aliases retain checked default provenance, including
ordinary, parenthesized and optional calls. Later source-name shadowing does
not retarget a saved alias. Arbitrary runtime pointers still require their full
concrete signature.

Supplied arguments run once, left to right, before missing trailing defaults.
Defaults run only when omitted. Owning results remain independent values;
discarded optional-call results receive automatic destruction. Nested captured
and immediate arrows retain the enclosing generic arguments, including
parameters used only in a body or default.

[Direct rest methods](cpp-rest-methods.md) use the same generic/default checks
with owned-array argument packing.

## Declaration and safety boundaries

Nested container and function types can appear in type defaults. Declaration
token collection preserves their balanced delimiters; the existing generic
parser checks names, constraints, defaults and the 16-parameter limit. Static
methods still share the class's 64-static-declaration limit with constants and
getters. A semicolon-free field or constant can precede a generic static method.

Static methods have no receiver and cannot use `this`. Instance calls do not
select them. Runtime bindings cannot masquerade as class qualifiers. Type-parameter/class-name
conflicts also reject rather than retargeting a call to a class. Wrong types,
literal ranges, missing inference evidence and unsupported owner/reference
signatures retain their ordinary diagnostics.

The class itself remains nongeneric. [Generic instance methods](cpp-instance-generic-methods.md)
use the existing read-only receiver policy. Generic getters,
generic overload groups, inheritance, imported source classes and
public nominal C++ class-template identity are separate capabilities. Native
C++ template imports continue to use their existing binding contracts.

Static methods lower to private ordinary generic functions. Class qualifiers
and private capture/checking nodes disappear before serialized KIR; there is
no runtime class instance, type dictionary, changed class ABI or manual memory
operation added by this feature. Hosted owning values retain normal allocation
and copy costs.

Go comparisons, compiler-input checks and native memory results are recorded in
[compiler verification](koichiro-compiler-verification.md).
