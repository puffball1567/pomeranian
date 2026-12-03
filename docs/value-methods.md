# Scalar defined types and direct value methods

The checked Kinmokusei bridge accepts nongeneric distinct types whose underlying
representation is a fixed-width integer or boolean. Enums and these defined
types can declare external value-receiver methods and call them directly on
both Go and C++ targets.

```typescript
type Count = distinct int64;
enum State: uint16 { Empty, Ready = 41, Complete }
alias Props = { count: Count, state: State };

public function clamp(this: Count): Count {
    return min(max(this, Count(0)), Count(42));
}
public function score(this: State): int64 { return int64(this); }

const Card = (props: Props): int64 =>
    int64(props.count.clamp()) + props.state.score();
const App = (): int64 => Card({ count: Count(1), state: State.Ready });
```

The two-file example imports the types and props from their defining module;
public methods are then available on those values. It prints `42` through the
production executable CLI:

```sh
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend cpp -entry App -executable examples/components/methods/main.km > program.cpp
c++ -std=c++20 -O2 program.cpp -o program
./program
go run ./tools/kinmokusei-bridge -frontend-root <path-to-kinmokusei> \
  -backend go -entry App -executable examples/components/methods/main.km > program.go
go run program.go
```

## Accepted composition

All eight fixed-width integer bases and boolean work. Chained defined bases,
transparent aliases to defined types, typed scalar constants, conversions and
defined-integer range bounds are connected. An enum may also use a fixed-width
defined integer base. Nominal source checks still reject implicit mixing of
different defined types or underlying typed values; supported explicit
conversions preserve the existing Go-compatible scalar behavior.

Methods support ordinary fixed-arity arguments and value/void results within
the existing KIR value model. This includes arrays, records and capture-free
callbacks as arguments or results, direct recursion, chained calls and generic
value helpers inside method bodies. Receivers can be computed values, array
elements or record fields. Returning an ordinary function from a method is
supported; returning a closure that captures `this` is not.

Same-spelled methods on different nominal types remain distinct even when the
types have identical runtime representations. A newly defined type does not
inherit its underlying defined type's method set. The checked frontend owns
visibility and requires explicit public methods for cross-module access.
Defined boolean values follow its explicit conversion rules, for example
`boolean(flag)` in an `if` condition and `Flag(!boolean(this))` as a result.

## Call lowering and safety boundary

Each method becomes a private ordinary KIR function with the value receiver as
its first parameter. Calls resolve the checked method declaration identity,
not a method-name lookup on an erased scalar type. Method helper names avoid
ordinary source function collisions; serialization retains neither source
paths nor byte offsets. The source receiver is evaluated once and passed by
value. Work on a local copy cannot update the caller's scalar slot.

Direct method calls retain the existing Go call-operand ordering, including
calls nested inside the receiver or arguments before surrounding arithmetic
checks. This is not a blanket rule that every receiver computation completes
before every argument call. Independent Go panic comparisons exercise this
distinction, alongside zero division, negative shifts and bounds errors.

There is no runtime vtable, receiver box, closure allocation, reference count
or user-managed release added by this translation. Native scalar helper calls
do not introduce a new memory-management mode. These representation facts and
bounded sanitizer results are not a performance or maximum-latency guarantee.

The generated module is a closed-world value translation, not a public Go
method-set or C++ class API. Runtime nominal reflection, dynamic interfaces and
foreign nominal contracts need additional type-identity support. Supported
generic value specializations may share representations, but method dispatch
in the accepted source path always uses checked concrete declarations.

Pointer receivers, defined aggregate types, structs/classes, generic receivers
or methods, variadic methods and bound method values remain unconnected.
`const f = value.method` is explicitly rejected because it needs captured
receiver storage and lifetime handling. Use a direct `value.method(...)` call
within this increment's scope; it is not silently converted into a callback.
Machine-width, floating-point and managed/reference bases are also unconnected.
Source export visibility follows [source modules](module-exports.md); the
composed Go-to-Nim route remains unconnected.

## Evidence

The five-file source matrix compares **91 values × 32 paths = 2,912 inputs plus
entry** against handwritten Go with actual defined types and receiver methods.
Eight additional failure paths compare handwritten/generated Go diagnostics
and C++ O0/O2 traps. Twenty-one rejection cases include module-private access,
bound method values, pointer receivers, captured `this`, nominal mismatches,
unsupported bases and overflow. Immutable AST reuse, relocation, receiver
identity rejection, helper name collisions and root-entry restrictions are
separate checks. The production CLI runs both output targets without a
handwritten entry driver. Actual safety and regression results are in
[verification results](verification-results.md#k3x-scalar-defined-types-and-value-methods).
