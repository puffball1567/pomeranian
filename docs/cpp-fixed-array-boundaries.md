# Fixed-array native template and span boundaries

## Arrays as template type arguments

Both `templateArguments` and `templateSpecialization` type entries accept
canonical fixed arrays with boolean/fixed-width integer or owning string leaves. Nested arrays
are supported through rank eight, including zero-length dimensions. Existing
canonical length checks apply. Record, owner and callback leaves are
not enabled by this extension.

```json
"templateArguments": ["array:2:array:2:u64"]
```

This selects a type argument equivalent to:

```cpp
std::array<std::array<std::uint64_t, 2>, 2>
```

For example, `template<class T> T copy_value(const T&) noexcept` can have a
binding with that type argument, matching array parameter/result types and
`parameterPassing: ["const-ref"]` plus `noEscape: true`.
The source caller receives an independent array value; modifying it does not
modify the original. The emitter includes `<array>` even when an array appears
only in template metadata, not in the ordinary function signature.

The structured alternative is
`{"kind":"type","type":"array:2:array:2:u64"}`. Constants still require scalar
types; array-valued non-type arguments remain unsupported. The compiler does
not infer storage feasibility or stack budgets from accepted array dimensions.

## Fixed-extent read-only spans

`parameterPassing: ["const-span-fixed"]` maps a source `array:N:T` to a native
`std::span<const T, N>` parameter by value. The extent is derived from the
source type, not independently specified in the catalog. For example,
`array:2:u64` selects `std::span<const std::uint64_t, 2>`.

The wrapper constructs the span directly from its `std::array` snapshot.
The array constructor enforces matching extent, including zero. Nested source
arrays produce fixed spans of const `std::array` elements. Existing
`const-span` keeps its dynamic-extent native signature; neither mode silently
substitutes for the other during exact overload selection.

All existing hosted-memory, trusted nonthrowing and `noEscape: true` rules
apply. This is read-only, call-scoped borrowing of a wrapper snapshot, not
caller storage. Mutable spans, reference-to-span parameters and returned spans
remain rejected. Creating the view does not allocate, but snapshot copies may
still cost time/storage. No zero-copy or bounded-memory guarantee is implied.

The native fixture exercises empty and nested array template specializations,
independent returned copies, and zero/scalar/nested fixed spans. Five native
signature cases distinguish matching, wrong/dynamic extent, mutable element
and reference-to-span declarations. Results are compared with handwritten Go
under O0/O2 with UBSan, ASan/UBSan, LSan and Valgrind.
