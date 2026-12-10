# Fixed-array native library APIs

Ordinary library exports accept and return fixed arrays of integer, boolean or string
values, including nested and zero-length arrays:

```ts
type Samples = int64[3];
export function adjust(values: Samples): Samples {
  values[0] += 1;
  return values;
}
```

The native C++ header exposes the concrete value shape, not a compiler-private
record or pointer-based adapter:

```cpp
std::array<std::int64_t, 3> adjust(std::array<std::int64_t, 3> p0) noexcept;
```

Generate implementation and header using the existing `-library` and `-header`
[driver modes](cpp-source-driver.md). The header includes its own `<array>` and
`<cstdint>` dependencies, plus `<string>` for public string values. Consumer and implementation may be compiled separately
with compatible C++20 toolchains.

Parameters and results use value semantics. Updating a parameter does not modify
the caller's original array. Copying a returned array creates an independent
value. Write `T[N]` for a fixed-length array. Nested `T[N][M]` types become
`std::array<std::array<T, M>, N>`. Zero-length arrays are valid values. Type
aliases share the original C++ type. Existing source rank and storage limits
continue to apply. The compiler also accepts the earlier prefix spelling
`[N]T` for existing source files.

Default array parameters remain source-call conveniences; C++ callers supply
every argument. This feature adds neither implicit borrowing nor user-managed
release. Large value copies and stack use must still be measured for a target;
no zero-copy or WCET guarantee is implied.

String elements use automatic owning values; see [string API contracts](cpp-library-strings.md).
Arrays of concrete [native callbacks](cpp-library-callbacks.md) are also supported.
Arrays of public [records](cpp-library-records.md) are supported through explicit
value adapters. General resource-owner or pointer elements remain unsupported, including
when nested inside an array. `export c` still rejects all array signatures.
Native array APIs may coexist with separately selected scalar C ABI exports in
the same module; the C header contains only those scalar exports. This is native
C++ library linkage, not a portable C array ABI or a promise of compatibility
between differing C++ standard libraries.
