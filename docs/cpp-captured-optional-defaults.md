# Optional defaults on saved callables

Initialized immutable captured arrows, their scope-bound aliases, immediate
arrows and saved value-method references can use trailing defaults in optional
calls. The target must have a fixed parameter list.
[Arrows inside generics](cpp-generic-optional-calls.md) also retain their
enclosing type arguments and default adapters.

```ts
class Counter {
  value: int64
  visit(amount: int64 = this.value): void {
    assert(amount == this.value)
  }
}

function result(): int64 {
  const base = 21
  const visit = (value: int64 = base, copy: int64 = value): void => {
    assert(value == copy)
  }
  const alias = visit
  alias?.();
  ((value: int64 = base): void => { assert(value == base) })?.();

  let original = new Counter(base)
  const saved = original.visit
  original.value = 99
  saved?.() // Both the receiver and its default still use 21.
  return 42
}
```

The [runnable example](../examples/captured-optional-defaults.kirsrc) returns 42.
Optional calls remain void operations; they discard the callee's result.

## Evaluation and ownership

Saving or aliasing a callable does not evaluate defaults. At a call, supplied
arguments run once, in order; missing trailing values then initialize left to
right in the existing default adapter. Defaults may use earlier arguments and
the saved environment. Supplying an argument skips that default expression.

A saved value-method reference keeps an independent receiver snapshot,
including supported owning arrays and Maps. Mutating the original receiver
does not change the saved reference. Nested capturing arrows retain the target
and saved environment of captured immutable callable aliases. Later lexical
shadowing does not retarget them.

The implementation reuses checked capture parameters and default adapters.
Private frontend capture markers do not escape into serialized KIR. No heap
closure object, runtime default dictionary, user release operation or KIR
opcode is added. Strings, arrays, Maps and records retain ordinary value-copy
and automatic destruction costs; this extension does not remove those costs.

## Remaining limits

Defaults are retained through a proved immutable callable identity. Mutable
bindings, callback parameters and arbitrary nullable, selected, returned or
getter-produced pointers still require their complete runtime signature.
A null runtime callee still suppresses its arguments.

Rest function values remain outside this extension. Generic captured default
omission uses the same forwarded enclosing arguments as ordinary calls;
existing supported full-arity calls remain available. Explicit type arguments
on local function values reject rather than being silently erased.

Existing capture and function-value ownership restrictions still apply:
mutable/uninitialized captures, escaping captured closures and unsupported
owner/reference signatures reject normally. There is no new manual memory
management interface.

Differential value/effect tests, ordinary rejections and native memory checks
are recorded in [compiler verification](koichiro-compiler-verification.md).
