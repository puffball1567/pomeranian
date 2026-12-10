# Copying native const-reference results

The explicit result mode `const-ref-copy` accepts an exact native `const T&`
return and copies it to an owning source value before wrapper arguments are
destroyed. It supports booleans, fixed-width integers, strings and fixed arrays
of supported scalar/string values through rank eight.

```json
{
  "resultPassing": "const-ref-copy",
  "resultLifetime": "until-copy"
}
```

For example, a native declaration
`const std::string& lookup(const std::string&) noexcept` can be registered
with source parameter/result type `string`, parameter mode
`string-const-ref`, `noEscape: true` and the result fields above.
The usual header, symbol, effects, noThrow and explicit trusted reason remain
required. Source callers receive a string, not a reference.

## Safety and value semantics

`until-copy` is an explicit trusted promise that the referenced value and all
storage needed to copy it remain valid and unmodified until copying finishes.
The compiler checks the presence and supported spelling of this contract; it
does not infer or Koichiro-prove a foreign implementation's lifetime.

References into borrowed wrapper arguments can satisfy this contract because
the return value is materialized before argument destruction. References into
native locals or destroyed native by-value parameters cannot satisfy it.
Shared library storage requires synchronization across both call and copy.
Parameter noEscape forbids library retention; the explicit result contract
permits immediate copying from returned references into borrowed input.

The source return type is a value, so return initialization performs the copy
while the referent is alive. String and nested-array copies are independent:
modifying them does not modify caller inputs or native storage. No user release
operation is introduced. Copying may allocate and is not zero-copy, bounded
work or freestanding operation. The native noThrow promise does not eliminate
possible allocation failure in the wrapper.

Exact signature selection rejects value, mutable-reference, rvalue-reference,
pointer and view returns in this mode. Resources, callback values, records and
arbitrary native classes are excluded. Reference identity and writable aliases
are not exposed.

Tests cover supported value families, serialization, required lifetime,
excluded types, exact native declarations, binary/empty/long strings, scalar
limits and independent copies of string arrays. Native comparisons and memory
checks include the compiler and generated calls.
