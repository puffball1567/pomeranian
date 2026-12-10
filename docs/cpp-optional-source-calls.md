# Direct optional source calls

Source instance and extension methods can be invoked directly with `?.(...)`.
Known named functions and static methods also support optional rest calls.
The expression remains void: any returned value is destroyed automatically.

```ts
class Inspector {
  expected: int64
  verify(head: int64 = this.expected, ...values: Array<int64>): Array<int64> {
    assert(head == this.expected)
    for (const value of values) { assert(value == head) }
    return values
  }
}

function verifyValue<T extends comparable>(this: T, value: T = this): void {
  assert(value == this)
}

function result(): int64 {
  const inspector = new Inspector(7)
  const values: Array<int64> = [7, 7]
  inspector.verify?.()
  inspector.verify?.(7, ...values)
  const value: int64 = 7
  value.verifyValue?.()
  return 42
}
```

The [runnable example](../examples/optional-source-calls.kirsrc) also includes
generic named/static rest calls and nullable function fields/getters.

## Selection and evaluation

Direct optional calls share ordinary call checking. This includes exact
overload selection, receiver inference, explicit and declared-default type
arguments, dependent value defaults and mixed rest value/spread segments.
A nonempty partial type list keeps the ordinary declared-default rule.
Fixed/rest overload groups have no implicit fixed-over-rest preference.
Ambiguity, wrong types, invalid constraints and illegal fixed-slot spreads
remain errors. Existing declaration and 64-rest-segment limits apply.

Receivers and supplied operands run once in source order. Missing defaults
run afterward inside the selected adapter. Class qualifiers retain ordinary
runtime-name conflict checks. Methods are statically known identities and
do not require a nullable receiver or dynamic method discovery.

Getters and function fields retain precedence over extension lookup. Their
runtime callee is evaluated once before arguments; null suppresses every
argument, including side effects and allocations. These pointers retain
their complete fixed signature: they do not acquire rest packing or omitted
defaults from a function with the same name.

## Representation and boundaries

After normal source checking, the compiler forms a private fixed-signature
reference to the selected function or default adapter. A rest array has
already been packed as one ordinary argument. Runtime getter/field calls
retain their nullable callee instead. Both forms use the existing optional
call in KIR and its automatic cleanup; there is no new opcode, runtime
default dictionary or manual lifetime operation.

This does not expose rest functions as first-class function values. Saving
a rest method, passing a rest identity as a callback or invoking a runtime
pointer with spread remains unsupported. Generic overload groups, native
variadic ABI, unsupported ownership/lifetime function signatures and bounded
rest storage remain separate work. Use an ordinary call to obtain a result.

Complete handwritten-Go comparisons and static/native memory checks are
recorded in [compiler verification](koichiro-compiler-verification.md).
