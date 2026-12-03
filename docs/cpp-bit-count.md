# Fixed-width bit counts

For rotations and bit/byte reversal, see [bit transformations](cpp-bit-transform.md).

The C++ source frontend exposes three builtins:

| Builtin | Result | C++20 lowering |
| --- | --- | --- |
| `popcount(value)` | Number of set bits | `std::popcount` |
| `countLeadingZeros(value)` | Zero bits before the highest set bit | `std::countl_zero` |
| `countTrailingZeros(value)` | Zero bits after the lowest set bit | `std::countr_zero` |

Each accepts exactly one `uint8`, `uint16`, `uint32` or `uint64` value, including
transparent aliases, and returns `int64`. Leading/trailing counts for zero equal
the input width; its population count is zero. Signed integers, bare integer
literals, booleans and aggregates are rejected. Use an explicit conversion when
the intended width or signed bit representation needs to be selected:

```ts
function result(): int64 {
  const mask = uint8(0b00110000);
  return popcount(mask) + countLeadingZeros(mask) + countTrailingZeros(mask);
}
```

The argument is evaluated once. Existing conditional laziness, integer conversion
rules and trapping argument expressions remain intact. Builtins can be used in
aggregate fields, callbacks and discarded call statements. Ordinary module
functions and local callable bindings shadow these names; builtins are not
first-class function values themselves.

KIR represents this as the validated `bit-count` operation with an unsigned
operand and an `i64` result. C++ emission uses the input's exact width rather than
C++ integral promotion. The retained Go emitter currently rejects this operation;
there is no silent fallback. Handwritten Go `math/bits` implementations serve as
independent test oracles, not a new Go product-output route.

No allocation, manual memory management or platform-specific instruction is
introduced. Whether an instruction is emitted depends on the C++ compiler's
optimization and target flags. This does not assert constant-time behavior or
WCET bounds, and is not unrestricted native-intrinsic or arbitrary C++ access.
