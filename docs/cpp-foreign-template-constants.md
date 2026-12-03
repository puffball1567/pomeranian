# Native template type and constant arguments

`templateSpecialization` selects a concrete native function template with an
ordered mixture of scalar/string/fixed-array types and typed integer/boolean constants. Use it
instead of the type-only `templateArguments` field; nonempty use of both is
rejected. Each list is limited to 16 arguments.

For a declaration such as:

```cpp
template<class T, std::uint64_t N, bool Reverse>
std::array<T, N> sequence(T seed) noexcept;
```

the binding contract can contain:

```json
"templateSpecialization": [
  {"kind": "type", "type": "u64"},
  {"kind": "constant", "type": "u64", "value": "2"},
  {"kind": "constant", "type": "bool", "value": "true"}
]
```

This is a contract-field fragment, not a complete catalog. The ordinary
parameter/result signature must match the specialization; here it uses
`u64` input and `array:2:u64` result. Header, symbol, effects, hosted memory,
nonthrowing and trusted-boundary rules remain unchanged.

Source code imports a concrete binding, without new template syntax:

```ts
import cpp { ReverseSequence } from "numeric";
function result(): int64 {
  const values = ReverseSequence(uint64(10));
  return int64(values[0]);
}
```

The declaration alone does not define the sequence algorithm; behavior comes
from its native implementation. A binding for size zero has a
separate source result type `[0]uint64`, not a runtime-variable array.

Constant values are strings to preserve all 64 bits through JSON consumers.
Integers must be canonical decimal: no leading plus, leading zeroes (except
`0`), negative zero, hexadecimal notation, separators or expressions.
Signed/unsigned range checks use the declared fixed-width KIR type.
Booleans accept only `true` or `false`. Type arguments cannot have a value.
Unknown kinds, unsupported types and excessive lists are rejected before
native compilation.

Emission uses typed constant expressions, for example
`static_cast<std::uint64_t>(2LL)`. This preserves the argument's type for
`template<auto V>`. Signed 64-bit minimum and unsigned maximum are emitted
without overflowing a signed literal. A native explicitly typed non-type
parameter can still apply C++'s permitted constant conversions; exact
function-pointer checking enforces the resulting function signature.

Native compilation checks kind/arity, constraints and the instantiated
parameter/result types, including array extent. Definitions or linked explicit
instantiations are still required. Pointer, reference, floating-point, string,
structural object, template-template and expression arguments are not enabled.
Omitted/empty lists keep the ordinary target spelling, not an explicit `<>`.

Tests execute sizes zero/two, both boolean values and signed/unsigned 64-bit
extremes alongside existing type-only bindings. Invalid shapes, kinds and
constraints are rejected by native signature checks. KIR/catalog tests cover
range and syntax rejection, digest/transport preservation and independent
copies of specialization lists.
