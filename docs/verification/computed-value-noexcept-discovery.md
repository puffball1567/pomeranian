# Computed noexcept in native value bindings

The [selection plan](../../internal/cppfrontendtest/testdata/computed_value_noexcept/selections.json)
imports a move-only packet returned by value, static methods that borrow it,
an explicit copy of a returned scalar reference, a fixed array argument, and a
string view. Clang validates the existing exact signatures with the selected
preprocessor definition and target. The selection plan still states the
non-retention and reference-lifetime assumptions.

The [Pomeranian program](../../internal/cppfrontendtest/testdata/computed_value_noexcept/main.pome)
compares individual call results against the same expectations as the
[handwritten C++](../../internal/cppfrontendtest/testdata/computed_value_noexcept/reference.cpp).
The [header](../../internal/cppfrontendtest/testdata/computed_value_noexcept/api.hpp)
has competing nonthrowing templates for the free function, static method, and
instance method. When the selected ordinary overload becomes potentially
throwing, discovery must fail even though a pointer typed with `noexcept`
alone can still select the template. The generated wrappers use a compile-time
identity check for the two pointer resolutions.

## Verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Frontend Kenbi | Ownership, bounds, and initialization ran at file scope over 246 translation units and 867 reported function-name entries, in batches of up to 25 files. Zero Red findings and zero unsafe vouches. |
| Native source Kenbi | The same checks covered 49 reported function-name entries in generated C++, seven in the separately checked header, and one in the handwritten reference. All six reported memory functions in the generated unit were verified. Zero findings and zero unsafe vouches before native compilation. |
| Binding and compiler CLI | `pomeranian-bindings -D` accepted six selections under the true build definition. `pomec emit`, `check`, `build`, and `run` accepted the resulting catalog. Reusing it with the false definition for the string-view overload failed the build and left no executable. |
| Differential and rejection tests | Generated and handwritten C++ agreed on every checked value and printed `42` at `-O0` and `-O2`. The generated program also printed `42` with GCC at `-O2`. Discovery rejected each of the six selected declarations independently under the false definition, including the three declarations with a competing template. |
| Runtime memory checks | ASan, UBSan, and Valgrind passed at `-O0` and `-O2`. Full Valgrind logging at `-O2` reported four allocations, four frees, zero bytes in use at exit, and zero errors. The automated LSan subtest skipped due to the sandbox's ptrace restriction. Standalone LSan at `-O2` outside the sandbox passed. |
| Regressions | Thirty-two frontend groups passed, covering automatic imports, class receivers, owner values, references, free operators, strings, verified imports, library builds, template specializations, scalar conversions, and void console entry points. The full KIR suite passed with a 30-minute deadline after removing an outdated rejection case for zero-argument void entry points. Binding discovery, binding CLI, source compiler, native build, Kenbi gate, compiler CLI, and coverage report package tests passed. |

## Checker identity

Kenbi 0.3.4 was built from release commit
`52894c197c3debf26fea3b5af6edeb6406eca02d`, source tree
`62dfb037f6f86dca23a2648793218374a9d41a6a`, using Nim 2.2.10 and checksums
0.2.2. The executable reports Ubuntu Clang 14.0.0-1ubuntu1.1 and has SHA-256
`9760b7a8710a363ab5a58d1009f9788e1afeffb022e78daa097705c38b3d6c79`.
The checkout was clean and matched the previously verified revision.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendComputedValueNoexceptDiscovery$' -count=1 -timeout=20m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir ./internal/cppbindings -timeout=30m
```
