# C ABI boolean boundary verification

`TestCABIByteConsumer` compiles a C11 consumer against the generated C header
and links it to generated C++20. It exercises renamed and direct C exports,
calls through an exported function to another internal function, a void
wrapper, and two independent generated APIs with the same module name.

The consumer checks all 256 × 256 = **65,536 byte pairs** per optimization
level, including noncanonical true values such as 2 and 255. Every result must
equal `(a != 0) == (b != 0)`. A separate handwritten Go program computes the
sum over the same domain; native aggregate output must match it. The aggregate
comparison supplements the per-input C assertions.

An additional **512 integer results** (64 inputs for each signed/unsigned
8/16/32/64-bit type) are compared individually with handwritten Go output.
The inputs cover truncation and signed/unsigned wrapping at width boundaries.
These tests use C ABI wrappers around KIR arithmetic lowering.

Header guards are derived from sorted public declarations, not the module
display name. Distinct APIs can be included together even when their module
names match. Reordering declarations, changing a function body or changing the
module display name leaves an unchanged public header byte-identical.

Executed checks:

- C++ O0 and O2: pass.
- Repeated header inclusion from C and C++, including implementation
  declarations with noexcept: pass.
- Global symbols: renamed internal implementation hidden, public name present.
- Valgrind full leak check with all leak kinds treated as errors: pass.
- Combined ASan/UBSan, with ASan leak detection disabled and PIE disabled: pass.
- Standalone LSan: pass in a separate execution outside the ptrace restriction;
  positive control detected 32 leaked bytes with exit code 23 (1.891 seconds).
- KIR serialization before and after emission: unchanged.
- Target and C ABI focused regression: 10 top-level tests passed (1.727 seconds).
  Its LSan subtest was skipped under ptrace; the separate LSan result is above.

Full repository regression was not run for this increment. Earlier PIE ASan
runs intermittently exited with a segmentation fault without a sanitizer
diagnostic; the non-PIE run passed. The precise cause of that startup failure
is not established by this test. The functions allocate no managed objects;
this workload checks
scalar ABI behavior, not ownership-bearing resource lifetimes. Test-owned
temporary artifacts and Go cache were removed after execution.

Reproduce from the repository root:

```sh
go test ./kir -run 'TestCABI|TestEmitCABIHeader|TestTarget' -count=1 -v
```

This record does not establish frontend C ABI integration or generated
Go/Nim C gateways. Planned-capability counts are unchanged.
