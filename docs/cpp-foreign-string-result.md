# Owning native string results

An explicit C++ binding may return a source `string` using
`resultPassing: "string-value"`. The native function must return exactly an
owning `std::string` by value and be declared `noexcept`. Hosted memory,
effects and an explicit trusted reason remain required.

For example, a binding catalog function can declare:

```json
{
  "name": "ReverseText",
  "parameters": [{ "name": "text", "type": "string" }],
  "result": "string",
  "contract": {
    "header": "text/api.hpp",
    "symbol": "text::reverse_bytes",
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed synchronous byte copy with no retained input view.",
    "parameterPassing": ["string-view"],
    "noEscape": true,
    "resultPassing": "string-value"
  }
}
```

```ts
import cpp { ReverseText } from "text";
function result(): int64 {
  const reversed = ReverseText("a\0b");
  assert(reversed == "b\0a");
  return len(reversed);
}
```

The generated wrapper uses an exact native function-pointer type:

```cpp
using kir_target_type = std::string (*)(std::string_view) noexcept;
```

There is no implicit conversion from `const char*`, `std::string_view`,
`std::string&` or `const std::string&`. Those declarations fail native signature
checking. Missing or inappropriate result modes fail KIR/catalog validation.
The result mode does not enable arguments; separate explicit
[string argument modes](cpp-foreign-string-parameters.md) select those.
String arrays use separate [owning array contracts](cpp-foreign-array-values.md).
Borrowed views require the separate explicit
[view-copy result contract](cpp-foreign-view-result.md); they are not accepted
by the owning-value mode.
This mode does not enable arbitrary
resource ownership or manual deallocation.

The returned string is an ordinary RAII value, independent of the input's
call-scoped view. Its bytes and explicit length are preserved, including NUL
and non-UTF-8 data. It can be stored, compared, indexed and passed back into
another imported function. C++ return-value elision/moves are available; no
zero-allocation or zero-copy guarantee is made for the whole source pipeline.
Large strings can allocate. Allocation failure inside a `noexcept` native
function terminates unless the library handles it internally; exception
translation is not implemented. This feature is not a bounded-memory or
freestanding contract.

Header and linked-library C++ ABIs must agree, including the standard library
and its string ABI. This is C++ interoperability, not a C ABI wrapper. The
explicit trust contract is not a proof of foreign-library correctness.

Tests exercise empty/short/long strings, binary bytes, result lifetimes after
the wrapper returns, repeated calls, byte order, exact signature rejection and
catalog/KIR serialization. The source fixture uses an independent handwritten
Go oracle and runs under O0/O2 with UBSan, ASan/UBSan, LSan and Valgrind.
