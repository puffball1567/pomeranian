# Owning string types in native templates

Native template type arguments accept `string` and fixed arrays with string
leaves, including empty and nested arrays through rank eight. Both
`templateArguments` and `templateSpecialization` support these types.

For `template<class T> T copy_value(const T&) noexcept`, a binding can use:

```json
{
  "name": "CopyText",
  "parameters": [{"name": "text", "type": "string"}],
  "result": "string",
  "contract": {
    "header": "text/api.hpp",
    "symbol": "text::copy_value",
    "templateArguments": ["string"],
    "parameterPassing": ["string-const-ref"],
    "resultPassing": "string-value",
    "noEscape": true,
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed synchronous owning copy; no retained input reference."
  }
}
```

The target becomes `copy_value<std::string>`. A string-array specialization
can use a type entry such as
`{"kind":"type","type":"array:2:array:2:string"}` and explicit
`array-const-ref`/`array-value` boundary modes. Source code still imports a
concretely typed function, without new generic syntax:

```ts
import cpp { CopyText } from "text";
function result(): int64 {
  const original = "hello";
  let copy = CopyText(original);
  copy += "!";
  assert(original == "hello");
  return len(copy);
}
```

Template type arguments do not implicitly authorize ordinary string arguments
or owning results. Missing boundary modes and trust/borrow contracts remain
errors. String and array-of-string non-type constants remain unsupported.
Native constraints, definitions, linkage and exact instantiated signatures
are still checked by the C++ toolchain.

The emitter supplies `<string>` and, where needed, `<array>` even when these
types appear only in template metadata and the ordinary signature is scalar.
It does not accept arbitrary native type-name text.

Copies preserve NUL/high bytes and remain independent after return. RAII,
hosted allocation, standard-library ABI and allocation-failure caveats are
unchanged. This is not zero-copy, freestanding or general class ownership.

Tests cover string and nested/empty string-array copies, metadata-only types,
signature/constraint rejection and independent mutation. Native results are
compared with handwritten Go under five modes. A native `sizeof(std::string)`
probe is checked only for positivity; its platform-specific size is not
equated to Go's string representation.
