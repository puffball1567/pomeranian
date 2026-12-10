# Explicit native function-template bindings

A binding catalog can select a C++ free-function template specialization using
the optional `templateArguments` contract field. Arguments are an ordered list
of canonical KIR scalar types: `bool`, `i8/i16/i32/i64` and
`u8/u16/u32/u64`, [owning strings](cpp-foreign-string-templates.md), or fixed arrays of those types
through rank eight. The maximum is 16 arguments. They are not C++ source text.

For a native declaration:

```cpp
template<class R, class T> R convert(T value) noexcept;
```

a binding can use:

```json
{
  "name": "Narrow",
  "parameters": [{"name": "value", "type": "u64"}],
  "result": "u32",
  "contract": {
    "header": "numeric/api.hpp",
    "symbol": "numeric::convert",
    "templateArguments": ["u32", "u64"],
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed unsigned integer conversion specialization."
  }
}
```

```ts
import cpp { Narrow } from "numeric";
function result(): int64 {
  return int64(Narrow(uint64(4294967297)));
}
```

The wrapper selects `&::numeric::convert<std::uint32_t, std::uint64_t>`
through an exact function-pointer cast. Native compilation checks the template,
constraints, parameter/result types, overload resolution and nonthrowing
signature. There is no implicit recovery to a different overload. Different
concrete specializations can have distinct catalog names and normal source
import aliases. Existing argument modes, effects and trust rules still apply.

The specialization must have a definition visible to the native compiler or
be explicitly instantiated in a linked native library. A declaration-only
header can pass signature checking without supplying linkable code; link
success is a separate requirement. The execution fixture uses explicit
instantiations in a separately compiled native translation unit.

An omitted/empty argument list keeps the existing native target spelling.
It does not request an explicit `<>` template-id. Template defaults/deduction
after supplied arguments follow C++ rules and must produce the exact pointer
signature. This is concrete template binding, not source-language generic
syntax, automatic specialization discovery or complete template support.

Mixed type and constant arguments use the structured
[`templateSpecialization` list](cpp-foreign-template-constants.md).
Template-template arguments and arbitrary class/record type
arguments and arbitrary native type names remain unsupported. Native concepts
are checked by C++ rather than interpreted by KIR. An explicit trusted
contract and successful Koichiro checks are not a proof for every possible
specialization.

Tests cover catalog transport and clone isolation, KIR serialization/digests,
invalid argument types/counts, exact native targets, eight signature cases and
three executed specializations. Handwritten Go comparisons include integer
boundary values and call ordering under five native execution modes.
