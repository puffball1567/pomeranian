# Call-scoped native string views

An explicit C++ binding can accept a source `string` as a native
`std::string_view` argument by declaring `parameterPassing: ["string-view"]`.
The binding still requires hosted memory metadata, a nonthrowing native
signature, an explicit trusted reason and `noEscape: true`.

```json
{
  "name": "TextBytes",
  "parameters": [{ "name": "text", "type": "string" }],
  "result": "u64",
  "contract": {
    "header": "text/api.hpp",
    "symbol": "text::byte_sum",
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed read-only byte processing with no retained view.",
    "parameterPassing": ["string-view"],
    "noEscape": true
  }
}
```

With this definition selected from a catalog, source code can use:

```ts
import cpp { TextBytes } from "text";
function result(): int64 {
  return int64(TextBytes("a\0b"));
}
```

The wrapper receives an owning string value and constructs the native view
from its `data()` and `size()`. Embedded NUL bytes and non-UTF-8 bytes are
preserved; there is no C-string scan, encoding conversion or terminator-based
truncation. Empty strings produce empty views. The view itself adds no
allocation, but the existing wrapper snapshot can copy/allocate; this is not
a claim of zero-copy access to caller storage.

The external function must neither modify the bytes nor retain the view or
its pointer past the call, including asynchronous use. This is an explicit
trusted promise, not a Koichiro-verified borrow lifetime. Exact native pointer
typing selects a by-value `std::string_view` parameter and checks `noexcept`.
Reference-to-view signatures and mutable character pointers are not accepted.

String parameters require an explicit string mode. Alternative
[`string-value` and `string-const-ref` modes](cpp-foreign-string-parameters.md)
select owning values and const references. Strings under ordinary
`value`, `const-ref` or `const-span`, implicit string arrays and native view
results remain rejected. Owning native string results use the separate explicit
[`string-value` result contract](cpp-foreign-string-result.md). Borrowed result
lifetimes are not supported. Existing scalar, array
and void result rules remain unchanged. `<string_view>` is included only for
modules using the mode, and the contract remains part of the KIR digest.

String arrays use separate explicit [owning array modes](cpp-foreign-array-values.md).

The source import fixture compares long strings beyond typical small-string
storage, embedded zero/high bytes and empty strings with handwritten Go.
Its native matrix covers O0/O2 with UBSan, ASan/UBSan, LSan and Valgrind. KIR
tests cover invalid modes/types/retention promises, serialization, exact view
emission and conditional header inclusion.
