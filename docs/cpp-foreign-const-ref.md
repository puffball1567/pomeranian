# Call-scoped native C++ const references

Constructed KIR foreign declarations can specify `parameterPassing` with one
entry per parameter: `value`, `const-ref`, `const-span`, `const-span-fixed`, or explicit
[string modes](cpp-foreign-string-parameters.md)
(`string-view`, `string-const-ref`, `string-value`, `c-string`). Omitting the list preserves scalar/fixed-array value
passing. Any borrowed parameter requires `noEscape: true` along with the
existing explicit trusted safety reason and nonthrowing contract.

```json
{
  "header": "matrix.hpp",
  "symbol": "matrix::change",
  "effects": "stateful",
  "noThrow": true,
  "safety": "trusted",
  "trustReason": "Reviewed implementation reads arguments only during this call.",
  "parameterPassing": ["const-ref", "value"],
  "noEscape": true
}
```

The language-facing wrapper still receives independent scalar/fixed-array
values. The external function borrows these wrapper-local snapshots, not the
caller's storage. Exact native function-pointer typing checks overload
selection, reference qualification, result type and `noexcept`. A successful
C++ build does not verify the no-retention promise: the external implementation
must not retain addresses, start asynchronous accesses or cast away const to
mutate these arguments. Violating the trusted contract remains unsafe.

Supported values are the existing booleans, fixed-width integers and nested
fixed arrays. Reference results, mutable references, raw pointers, foreign
owners, arbitrary C++ classes and templates remain unsupported. This does not
prove Koichiro-verified borrow contracts. The independent frontend now connects
named `import cpp` through [explicit binding catalogs](cpp-binding-catalog.md). It also
does not claim zero-copy access to caller storage; wrapper snapshot costs
remain explicit. Contracts are serialized and included in the KIR digest.

The differential fixture uses a separately compiled C++ function accepting a
matrix and scalar by const reference. It compares results, observable call
order and call counts with handwritten Go, across 480 inputs plus an entry
probe. The native matrix covers GCC O0/O2, Clang O2, ASan, UBSan, Valgrind and
standalone LSan with a positive leak control.

## Read-only span arguments

`const-span` requires a fixed-array source parameter and selects a native
`std::span<const Element>` parameter by value (dynamic extent). The wrapper
constructs the view from its array snapshot's data and size. Arrays of arrays
produce spans of const `std::array` elements; zero-length arrays produce empty
spans. The source still has a fixed array type and length: this is not a new
source dynamic-array type or a C pointer/length pair ABI.

For example, a catalog parameter typed `array:4:u32` with passing mode
`const-span` selects `std::span<const std::uint32_t>` in the native signature.
The catalog must separately describe each supported source array shape.
Fixed extents use the separate
[`const-span-fixed` mode](cpp-fixed-array-boundaries.md). Mutable spans, reference-to-span parameters and span
results are not supported. The exact function-pointer cast rejects incompatible
native signatures rather than relying on implicit conversions.

`<span>` is included only for modules that use this mode. No allocation is
introduced by constructing the view itself, but the wrapper's existing value
snapshot remains: this does not claim zero-copy access to caller storage.
The external function must not retain/copy the view for later use or cast away
const to mutate elements. This obligation is still an explicit trusted contract,
not a Koichiro-verified lifetime proof. Source import tests exercise empty, scalar
and nested-array views alongside existing const-reference calls.
