# Length-delimited native string buffers

The explicit `string-buffer` parameter mode expands one source string to
`const char*` followed by `std::size_t`. The count is the byte length, excluding
the trailing terminator. Embedded NUL and high bytes are preserved. Unlike
`c-string`, this mode does not reject embedded NUL or use terminator-based length.

For `std::uint64_t inspect(const char*, std::size_t) noexcept`, register one
source parameter of type `string`, result `u64`, and these fields alongside
the header, symbol, effects and explicit trust contract:

```json
{
  "parameterPassing": ["string-buffer"],
  "noEscape": true,
  "noThrow": true
}
```

Source callers pass only the string. Multiple string buffers can be interleaved
with ordinary arguments or fixed-array buffers; each expands in place into its
own pointer/count pair. Empty strings pass `nullptr, 0`; the native library
must accept that pair without dereferencing it.

The wrapper owns a string snapshot for the call. The library must not mutate
the bytes, retain the pointer or release the storage. The `noEscape` promise
is trusted, not an inferred borrow proof. Snapshot copying can allocate; this
hosted feature makes no zero-copy, bounded-memory or freestanding guarantee.

Exact overload selection rejects mutable pointers, unsigned-byte pointers,
different count types, missing counts and throwing declarations. Aliases
identical to the required types are accepted. No returned-pointer ownership,
automatic C ABI shim, source pointer API or transcoding is introduced.

Tests cover serialization and invalid contracts, empty/short/long strings,
NUL/high bytes, independent caller values, multiple buffers and call ordering.
Native results are compared with handwritten Go and memory checks exercise
both the compiler and generated calls.
