# Clang declaration discovery

[Native class operations](cpp-class-discovery.md) additionally cover eligible
public constructors and methods through existing automatic owners.
[Scoped native enums](cpp-native-enums.md#declaration-discovery) additionally
support explicit enum-member selections and enum-valued free/static calls.

`pomeranian-bindings` reads selected native declarations through Clang and generates
the existing version-1 [binding catalog](cpp-binding-catalog.md). The catalog is
then supplied to the normal Pomeranian compiler. Source syntax stays `import cpp`.
Signature discovery does not infer ownership, purity, non-retention or Koichiro
verification. Reviewed contracts remain explicit inputs.

## Automatic scalar imports

Register a reviewed header once in the project configuration. The compiler
uses Clang to discover each requested declaration from the entry file and its
source dependencies. Reusing the same C++ function under multiple source
aliases requires only one discovery.

```json
{
  "version": 1,
  "entry": "main.pome",
  "includeDirs": ["native"],
  "cppHeaders": [
    {
      "name": "demo",
      "header": "demo.hpp",
      "namespace": "vendor::demo",
      "trustReason": "Reviewed this header's scalar API as a native trust boundary."
    }
  ]
}
```

```ts
import cpp { add as sum } from "demo";

function result(): int64 {
  return sum(20, 22);
}
```

`pomec run -project pomeranian.json` discovers `vendor::demo::add` using
the configured native include paths and definitions. Omit `namespace` for
global C or C++ functions. Supply the usual linker inputs for APIs defined
outside the header.

Automatic discovery supports unambiguous free functions taking scalars by
value and returning a scalar or `void`. For a C++ function declared with
`noexcept(expression)`, Clang checks the generated nonthrowing function pointer
using the same header, definitions and target as discovery. A potentially
throwing declaration fails before a binding is returned. Ambiguous overloads, borrows, classes
and ownership transfers require explicit bindings. Existing `cppBindings`
entries take precedence for the same library and name. Automatically
discovered calls are stateful, use the registered trust reason and go
through the normal Koichiro check on the generated C++ before native build.

An inline C++ namespace can be omitted from the configured namespace, as
in an ordinary C++ call. For example, a declaration in
`vendor::v2::math` with `inline namespace v2` can be discovered through
`"namespace": "vendor::math"`. Discovery keeps the declaration's lexical
namespace when resolving its types. It also collects overloads from both
enclosing and inline namespaces. Automatic imports require one candidate,
and an explicit discovery plan can select an exact signature when the
overload is distinguishable. Clang checks the generated adapter using the
requested public spelling.
[Inline namespace example](../internal/cppfrontendtest/testdata/automatic_inline_imports/main.pome) and
[verification](verification/inline-namespace-discovery.md).

[Computed `noexcept` example](../internal/cppfrontendtest/testdata/automatic_noexcept_imports/main.pome)
and [verification](verification/computed-noexcept-discovery.md).

The regression suite covers a relative source module, repeated selections with
aliases, preprocessor definitions, and comparison with handwritten C++. It
also checks diagnostics for missing symbols, overloaded functions, reference
parameters and throwing declarations.
[Automatic scalar import test](../internal/cppfrontendtest/automatic_imports_test.go)

Frontend validation used Kenbi 0.3.2 from
`3242919cbd74f5610d3ea1ecfc2cc7ffbbea4b1b`, with checker SHA-256
`7a4d07055a387f5b05504e3437838e65fd1af25248ca05d36c83a9ed2a4fe6c0`.
The ownership, bounds and initialization gate passed its positive control and
reported zero Red findings across 244 frontend translation units.
The generated program matched handwritten C++ and passed ASan/UBSan and
Valgrind. Standalone LeakSanitizer was blocked by the verification
environment's ptrace restrictions.

## Explicit declaration selections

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

Native compilation still needs the header include directory. Run Koichiro before
building/executing generated C++, as in the compiler's verification workflow.
Discovery itself invokes Clang with `-fsyntax-only` and AST JSON output; it does
not generate native object code, run API functions, install or link libraries.
`-I` and `-D NAME=TOKEN` are repeatable. `-clang`, `-target` and `-sysroot` select the declaration
toolchain explicitly. The later native build must use a compatible target,
headers and toolchain; discovery is not a cross-target execution proof.

## Supported declaration slice

- Named free functions, nested named namespaces, inline namespace lookup for
  free functions and their typedefs, and repeated declarations.
- Typedef/using aliases resolving to exact native scalar types.
- Boolean, signed/unsigned 8/16/32/64-bit integers, float/double and void results.
- Scoped enum identities with target-exact fixed integer representations, named
  members selected with `kind: "enum-member"`, and enum-valued free/static calls.
- By-value scalar parameters, plus scalar const references with an explicit
  `noEscape` promise. The wrapper borrows its own value snapshot.
- Bare/resolved literal `noexcept` C++ declarations, plus computed `noexcept`
  on by-value scalar free functions checked by live Clang discovery. C-linkage
  no-throw behavior remains a reviewed promise.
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

Live discovery supports `noexcept(condition)` in the existing explicit
free-function and static-method profiles. This includes supported array and
string arguments, native owner arguments and results, and explicitly selected
reference copies. Clang checks the exact pointer with the supplied header,
target, and definitions. Both discovery and the generated adapter check that
adding `noexcept` to the pointer type preserves the selected C++ declaration
when a competing template overload is available.
[Verification](verification/computed-value-noexcept-discovery.md)

## Remaining work and limits

General class layouts and inheritance, generic templates, unscoped enums,
arbitrary record and pointer types, function pointers, variadic functions, and
internal-linkage functions remain outside discovery. The
[free value profile](cpp-native-free-values.md) describes the supported string,
array, and reference argument modes.
Live Clang discovery supports computed `noexcept` on selected
[native class methods](cpp-class-discovery.md#overloads-and-lifetime-rules).
Computed exception specifications on constructors and nondefault calling
conventions remain outside discovery.
Anonymous namespaces and local declarations are not exposed. Public class
operations use the separate class profile linked above. Default arguments are not imported; discovered wrappers retain full
native arity. Namespace aliases remain unsupported by discovery. Mixed C/C++
linkage selections in one header retain the existing
catalog restriction. A bare C header needs its normal C++ linkage guards or an
adapter; source `import cpp` is unchanged.

Plans are strict JSON, limited to 1 MiB and 256 selections. Namespace-filtered declaration captures share a
64 MiB budget, diagnostics are bounded at 64 KiB per query, the visited declaration
inventory at 250,000 nodes/256 namespace depth, and the full query operation at
two minutes. There is no
persistent AST cache. The plan/AST query is separate from Koichiro's narrower
borrow-verification profile for `// @koichiro` native imports; generated `trusted` contracts
do not automatically satisfy that profile.

See the [runnable example](../examples/native-discovery/main.kirsrc) and
[executed verification](verification/header-discovery.md).

The primary command is `pomeranian-bindings`. The previous
`hakuryu-bindings` entry remains available with the same options and generated
catalog content; only its help/usage label retains the compatibility name.
