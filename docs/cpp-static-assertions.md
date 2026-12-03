# Target compile-time assertions

`staticAssert(condition)` checks a boolean constant/layout expression when the
generated C++ is compiled:

```ts
type Packet = { a: uint8, count: int64 };
function result(): int64 {
  staticAssert(sizeOf<int64>() == 8);
  staticAssert(alignOf<Packet>() >= alignOf<int64>());
  staticAssert(offsetOf<Packet>(count) >= sizeOf<uint8>());
  return 0;
}
```

A false condition causes a C++ compilation error with `KIR static assertion
failed`. Generating KIR or C++ alone does not establish that the condition passed:
the target compiler must compile the artifact. Runtime branches do not suppress
the check, and assertions in otherwise unused non-template functions are still checked.
Dependent assertions in generic functions are checked when the target compiler
instantiates the template; see [generic layout queries](cpp-generic-layout.md).
An accepted assertion evaluates to boolean true and emits no runtime check.

The initial constant-expression surface includes integer/boolean literals,
sizeOf/alignOf/offsetOf, integer conversions, unary operations, comparisons,
boolean operations, addition/subtraction/multiplication and bitwise operations.
Fixed-integer arithmetic retains existing wrap semantics. Division/remainder,
shifts, function calls, value lookups (including local const bindings), array
construction and other operations are rejected even in short-circuited branches.
This is not yet a general constexpr interpreter or constant-propagation engine.

The frontend checks the allowed expression shape. KIR separately validates it;
C++ emission uses static_assert around the target expression. The retained Go
emitter fails closed rather than moving the condition to a runtime panic.
Like other builtins, an ordinary function or local callable named staticAssert
shadows the builtin. Conditions cannot execute user code or allocate memory.

This can enforce selected type layout assumptions or fixed numeric limits. It
does not by itself prove stack/heap bounds, loop termination, target WCET,
external ABI compatibility or memory safety of an entire program.
