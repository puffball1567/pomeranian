# Generic extension methods

Private source functions with an explicit `this` parameter can be generic.
The receiver participates in ordinary type inference and is passed by value.

```ts
function choose<T>(this: T, value: T = this): T {
  return value
}

function appendValues<T extends comparable>(
  this: Array<T>, ...values: Array<T>
): Array<T> {
  return [...this, ...values]
}

function result(): int64 {
  let original: int64 = 40
  const saved = original.choose
  original = 0
  const values: Array<int64> = [1, 2]
  const combined = values.appendValues(3, ...values)
  assert(len(combined) == 5)
  return saved() + 2
}
```

The [runnable example](../examples/generic-extensions.kirsrc) returns 42.
It also checks fixed-array, Map and function receivers, including an independent
saved Map snapshot and a bound function-receiver call.
The saved method retains its original receiver independently of later writes.
Owning strings, arrays and supported aggregate values use automatic copies
and cleanup, following the existing generic value and bound-callable rules.

## Inference and shape matching

Receivers may contain generic parameters in scalar, fixed-array, dynamic-array,
Map, function-signature and supported structural-record positions. Repeated
parameters must agree, declared constraints must hold and the substituted
receiver must have exactly the actual type. Array rank/extent, container kind,
record field names and function arity are preserved. Matching does not use C++
implicit conversions or structural subtyping of nominal classes.

Direct dot and literal-key calls combine receiver evidence with ordinary
argument inference. Generic recursion, dependent defaults and homogeneous
rest packs reuse ordinary call checking. Explicit type arguments must agree
with the receiver's actual type. A nonempty partial type list retains the
ordinary declared-default rule; it does not infer missing entries from later
arguments or from a saved receiver.

For a non-rest `const` method reference, receiver evidence and a complete visible
function annotation infer type arguments together. Visible annotations exclude
the receiver. Uninferred parameters need declared defaults or explicit types.
The selected types and frozen receiver survive const aliases, permitted
immutable nested captures and direct/optional default calls. Mutable storage,
general callback passing and escaping environments retain their existing
restrictions. Optional calls remain void operations that discard any returned
value; use an ordinary call when its result is needed. Generic symbolic
callable values require the existing copyability
proof; unconstrained parameters do not become safe captures merely because a
method declaration is generic.

## Dispatch and boundaries

The receiver runs once before supplied arguments. Missing defaults run later
inside the existing default adapter. Member-name shadowing, field/getter
precedence and existing copy/ownership checks remain in force.

An overload group can be declared, and receiver matching alone may select a
unique method. For ordinary calls with multiple receiver-compatible candidates
including a generic method, checking rejects instead of choosing an implicit
priority. [Immediate array callbacks](cpp-method-overload-inference.md) also
use exact element/index/seed evidence to select a unique generic candidate.
Nongeneric exact overloads keep
their existing behavior. Generic classes,
first-class rest methods, native variadic ABI and
bounded rest storage remain separate work.

Unique `Box` owners and borrowed `Ref` values do not gain generic support
through receiver inference. Owned-scalar generic specialization is rejected;
saving a Box/Ref method still requires an ownership/lifetime signature.

The compiler emits existing generic functions, explicit receiver/value
parameters and ordinary KIR calls. No runtime method table, erased callable
allocation, new KIR opcode or manual lifetime operation is introduced.

Complete handwritten-Go comparisons and static/native memory checks are
recorded in [compiler verification](koichiro-compiler-verification.md).

[Direct optional source calls](cpp-optional-source-calls.md) also support method
and known rest invocations while preserving void optional-call semantics.

[Extension methods across modules](cpp-module-extensions.md) preserve defining
identities through named/default imports and re-exports.

[Saved rest methods](cpp-saved-rest-methods.md) support inferred const bindings,
immutable aliases and local ordinary/optional calls without exposing general
rest function pointers.
