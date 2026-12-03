# Clang declaration discovery

[Native class operations](cpp-class-discovery.md) additionally cover eligible
public constructors and methods through existing automatic owners.
[Scoped native enums](cpp-native-enums.md#declaration-discovery) additionally
support explicit enum-member selections and enum-valued free/static calls.

`pomeranian-bindings` reads selected native declarations through Clang and generates
the existing version-1 [binding catalog](cpp-binding-catalog.md). The catalog is
then supplied to the normal Pomeranian compiler. Source syntax stays `import cpp`.
Signature discovery does not infer ownership, purity, non-retention or Kenbi
verification. Reviewed contracts remain explicit inputs.

For example, a header can expose:

```cpp
#include <cstdint>
namespace demo {
inline std::uint64_t mix(std::uint64_t x, const std::uint64_t& y) noexcept {
  return (x ^ y) + std::uint64_t{17};
}
}
```

The selection plan names the native declaration and its source-facing name:

```json
{
  "version": 1,
  "library": "demo",
  "header": "api.hpp",
  "functions": [{
    "name": "Mix",
    "symbol": "demo::mix",
    "noEscape": true,
    "trustReason": "Reviewed synchronous scalar reference is never retained."
  }]
}
```

Parameter names, types, arity, passing modes and result type come from Clang.
Effects default to `stateful`; `pure` must be explicitly requested after review.
Generated parameter names are stable `p0`, `p1`, etc., including unnamed or
source-keyword native parameters. Outputs are deterministic and pass the normal
catalog/KIR validator, including every selected entry, before being returned.
The tool also asks the same Clang to syntax-check the generated exact-signature
adapters against the actual header. Deleted, immediate-only or otherwise
unaddressable declarations cannot escape as apparently usable bindings. Both
queries are declaration/semantic checks without native object-code generation.

```sh
go run -buildvcs=false ./tools/pomeranian-bindings \
  -plan examples/native-discovery/selections.json \
  -I examples/native-discovery > bindings.json

go run -buildvcs=false ./tools/pomec \
  -frontend <checked-frontend> -cpp-bindings bindings.json \
  -executable examples/native-discovery/main.kirsrc > program.cpp
```

Native compilation still needs the header include directory. Run Kenbi before
building/executing generated C++, as in the compiler's verification workflow.
Discovery itself invokes Clang with `-fsyntax-only` and AST JSON output; it does
not generate native object code, run API functions, install or link libraries.
`-I` is repeatable. `-clang`, `-target` and `-sysroot` select the declaration
toolchain explicitly. The later native build must use a compatible target,
headers and toolchain; discovery is not a cross-target execution proof.

## Supported declaration slice

- Named free functions, nested named namespaces and repeated declarations.
- Typedef/using aliases resolving to exact native scalar types.
- Boolean, signed/unsigned 8/16/32/64-bit integers, float/double and void results.
- Scoped enum identities with target-exact fixed integer representations, named
  members selected with `kind: "enum-member"`, and enum-valued free/static calls.
- By-value scalar parameters, plus scalar const references with an explicit
  `noEscape` promise. The wrapper borrows its own value snapshot.
- Bare/resolved literal `noexcept` C++ declarations and already declared C
  linkage in C-compatible headers. C no-throw behavior remains a reviewed promise.
- Exact overload selections. No implicit conversion ranking is reimplemented.

An overload selection supplies canonical KIR types, for example:

```json
"signature": { "parameters": ["i64"], "result": "i64" }
```

When value and const-reference overloads share these types, additionally select
`"parameterPassing": ["value"]` or `["const-ref"]`. A noescape promise never
silently chooses an overload. Ambiguous, missing or unsupported selections fail
without partial catalog output. Native C++ still performs exact function-pointer
and nonthrowing checks when compiling generated wrappers.

Target probes use the same Clang translation unit to determine the native
representations of `std::intN_t`/`std::uintN_t`. Equal width alone is insufficient:
`long` and `long long` need not be interchangeable in a C++ function pointer.
Only exact supported representations map; other nominal types reject instead
of silently casting a different ABI. These checks preserve target distinctions
without assuming the compiler tool's host integer layout.

## Remaining work and limits

General class layouts/inheritance/templates, unscoped enums, records, arrays, strings, pointers, mutable/
rvalue references, reference results, function pointers, variadic functions,
internal-linkage functions and template discovery remain outside this initial
slice. Explicit catalogs continue to support their broader existing profiles.
Computed exception specifications and nondefault calling conventions reject.
Anonymous namespaces and local declarations are not exposed. Public class
operations use the separate class profile linked above. Default arguments are not imported; discovered wrappers retain full
native arity. Inline namespace aliases/namespace aliases are not resolved by
the selector. Mixed C/C++ linkage selections in one header retain the existing
catalog restriction. A bare C header needs its normal C++ linkage guards or an
adapter; source `import cpp` is unchanged.

Plans are strict JSON, limited to 1 MiB and 256 selections. Namespace-filtered declaration captures share a
64 MiB budget, diagnostics are bounded at 64 KiB per query, the visited declaration
inventory at 250,000 nodes/256 namespace depth, and the full query operation at
two minutes. There is no
persistent AST cache. The plan/AST query is separate from Kenbi's narrower
borrow-verification profile for `// @kenbi` native imports; generated `trusted` contracts
do not automatically satisfy that profile.

See the [runnable example](../examples/native-discovery/main.kirsrc) and
[executed verification](verification/header-discovery.md).

The primary command is `pomeranian-bindings`. The previous
`hakuryu-bindings` entry remains available with the same options and generated
catalog content; only its help/usage label retains the compatibility name.
