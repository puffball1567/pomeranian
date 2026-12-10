# Copying native spans into fixed arrays

Two explicit result modes copy a native read-only span into an independent
fixed-array value:

| Mode | Native result for source `array:N:T` |
| --- | --- |
| `array-span-copy` | `std::span<const T>` |
| `array-span-fixed-copy` | `std::span<const T, N>` |

Both require `resultLifetime: "until-copy"`, an explicit trusted reason and
the ordinary nonthrowing header/symbol/effects contract. Supported element
types are booleans, fixed-width integers, strings and nested fixed arrays,
with the existing rank-eight array limit. Resource, callback and record
elements are not accepted.

```json
{
  "resultPassing": "array-span-copy",
  "resultLifetime": "until-copy"
}
```

The native function is called once. Dynamic span length must equal the source
array length; a mismatch traps before accessing or copying any element.
No truncation or padding occurs. Fixed extent is checked by exact native
signature selection. Empty spans produce empty arrays without dereferencing
their data pointer.

The generated wrapper copies each value before its own argument snapshots are
destroyed. String/nested-array elements are independent owning values after
the copy. The view itself never reaches source code and requires no user
deallocation. Copying may allocate for strings and may be expensive; this is
a hosted value-copy boundary, not zero-copy or bounded-memory support.

The library must guarantee that the view and all storage needed to copy its
elements remain valid and unmodified until copying completes. This lifetime
promise is trusted, not inferred or Koichiro-proved. A span into a native local or
destroyed by-value parameter violates it. Views into borrowed wrapper arguments
may qualify; mutable shared storage needs synchronization spanning both the
call and copy. Parameter noEscape forbids library retention, while this result
contract separately permits immediate copying from borrowed inputs.

Exact native return typing rejects mutable elements, wrong extents, wrong
element types and throwing declarations. A dynamic span's length check is
treated as an observable wrapper effect even when the native function is pure.
The check does not validate arbitrary native pointer provenance or repair
a malformed/dangling span.

Tests cover contracts, serialization, empty results, dynamic/fixed string-array
copies, independent mutation, exact signatures, explicit mismatch traps and
handwritten-Go comparison under sanitizer and Valgrind configurations.
