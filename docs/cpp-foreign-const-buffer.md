# Read-only pointer and element-count arguments

The explicit `const-buffer` parameter mode maps one fixed scalar array to two
adjacent native arguments: `const T*` followed by `std::size_t`. The count is
the number of elements, not bytes. Ordinary parameters and additional buffers
retain their declared order.

For a native declaration `std::uint64_t bytes(const std::uint8_t*, std::size_t)
noexcept`, register one source parameter of type `array:3:u8`, result `u64`,
and the following fields alongside the header, symbol, effects and trust fields:

```json
{
  "parameterPassing": ["const-buffer"],
  "noEscape": true,
  "noThrow": true
}
```

Source callers pass only the array; they cannot supply a mismatched count.
The wrapper passes its value snapshot's data and size. An empty fixed array
passes `nullptr, 0`; the library must accept this pair without dereferencing it.
Embedded zero and high bytes are ordinary elements, unlike `c-string` mode.

Only one-dimensional arrays of booleans or fixed-width integers are supported.
Strings, nested arrays, records, resources and arbitrary pointer arguments are
not accepted. Native overload selection requires the exact pointer/count types
and a nonthrowing declaration. A type alias identical to `std::size_t` works;
other count types are not silently converted.

The library must not mutate the elements or retain their address after the call.
`noEscape` is a trusted contract, not an inferred lifetime proof. No ownership
is transferred. Hosted wrapper snapshots can incur copying; this mode does not
promise zero-copy or freestanding operation and does not generate a C ABI shim.

Contract tests cover serialization, invalid element shapes and borrow promises.
Native tests exercise two buffers separated by an ordinary argument, empty
buffers, unchanged source arrays and exact signature rejection. Results are
compared against handwritten Go with sanitizer and Valgrind configurations.
