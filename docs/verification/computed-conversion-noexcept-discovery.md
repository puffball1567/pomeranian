# Computed noexcept on scalar conversion operators

The [selection plan](../../internal/cppfrontendtest/testdata/computed_conversion_noexcept/selections.json)
imports explicit conversions to `std::uint64_t` and `bool` through a public
class alias. It selects separate readonly, mutable, and consuming receivers.
The [header](../../internal/cppfrontendtest/testdata/computed_conversion_noexcept/api.hpp)
uses a build definition in its exception specifications and tests a lambda with
a trailing return type inside a `noexcept` expression. A free function in the
same header uses both the nested lambda arrow and an outer trailing return type.

[Pomeranian](../../internal/cppfrontendtest/testdata/computed_conversion_noexcept/main.pome)
and [handwritten C++](../../internal/cppfrontendtest/testdata/computed_conversion_noexcept/reference.cpp)
check each intermediate value, the mutable receiver's state, and the final
result. Rejection cases exercise a false build definition and a throwing
mutable overload alongside a nonthrowing const overload.

## Verification

Linux x86-64 with Clang 14.0.0, GCC 11.4.0, and Valgrind 3.18.1.

| Check | Result |
| --- | --- |
| Frontend Kenbi | Ownership, bounds, and initialization ran at file scope across 246 translation units and 867 reported function-name entries in batches of up to 25 files. Zero Red findings and zero unsafe vouches. |
| Native source Kenbi | The same checks covered 39 reported function-name entries in generated C++, four in the separately checked header, and one in the handwritten reference. All six reported memory functions in the generated unit were verified. Zero findings and zero unsafe vouches before native compilation. |
| Binding and compiler CLI | `pomeranian-bindings -D` emitted all six selections for the true definition and rejected the false definition with empty catalog output. `pomec emit`, `check`, `build`, and `run` accepted the true definition. A build with the existing catalog and the false definition failed at the source gate and left no executable. |
| Differential and rejection tests | All intermediate values and final output `42` matched handwritten C++ at `-O0` and `-O2`. The generated program also printed `42` with GCC at `-O2`. Clang rejected five selections independently under the false definition and rejected the throwing mutable overload alongside its nonthrowing const counterpart. AST-only discovery rejected an unchecked computed conversion. |
| Runtime memory checks | ASan, UBSan, and Valgrind passed at `-O0` and `-O2`. Full Valgrind logging at `-O2` reported two allocations, two frees, zero bytes in use at exit, and zero errors. The automated LSan subtest skipped under ptrace restrictions. A standalone LSan run at `-O2` completed outside the sandbox. |
| Regressions | Twenty-eight frontend groups passed, including scalar conversions, qualified receivers, member templates, computed exception specifications, and verified imports. Binding discovery, binding CLI, source compiler, native build, Kenbi gate, compiler CLI, and coverage report package tests passed. |

## Checker identity

Kenbi 0.3.4 was built from release commit
`52894c197c3debf26fea3b5af6edeb6406eca02d`, source tree
`62dfb037f6f86dca23a2648793218374a9d41a6a`, using Nim 2.2.10 and checksums
0.2.2. It reports Ubuntu Clang 14.0.0-1ubuntu1.1. Executable SHA-256
`9e9867699d550def8b2d6fe5822e2c74eec6a4dc5bf0af18b479ed9ffab73464`.
The clean checkout matched the previously verified Kenbi revision.

## Reproduce

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendComputedConversionNoexceptDiscovery$' -count=1 -timeout=20m
go test -buildvcs=false ./internal/cppbindings ./internal/bindingcli
```
