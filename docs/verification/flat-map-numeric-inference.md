# Numeric inference in unannotated flatMap chunks

In an unannotated `flatMap` callback, checked array returns can establish
the numeric element type of plain number-only chunks. The frontend collects
evidence from conditional branches and block returns before checking the
closed literals. It uses the ordinary numeric range and array element
checks. If no checked array establishes a width, literals use their
ordinary defaults.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_numeric_inference.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_numeric_inference_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All six stdout lines (79 bytes) matched with empty program stderr. Cases cover nested conditions, fixed input, Box payloads, the minimum `int8`, the maximum `uint64`, `float32` and ordinary integer defaults. |
| KIR | Owning chunks use `uint8`, `int8`, `uint64`, `float32` and `int64` as their element types. Equal fixed chunks produce a fixed `[2]uint8` result on fixed input. |
| Static rejections | Seven controls cover both narrow integer bounds, a floating literal with integer evidence, an already typed incompatible chunk, conflicting checked array widths, a large literal with the default `int64` type and an ordinary conditional outside `flatMap`. They emit no KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 793 reported function-name entries. Generated C++ reported 97 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` at the trusted frontier. |
| Valgrind | Each generated-code run recorded 34 allocations, 34 frees, zero live bytes and zero errors at `-O0` and `-O2`. The frontend made 26,411 allocations and frees on acceptance and 1,071 on the out-of-range rejection, with zero live bytes and zero errors on both paths. Instrumented acceptance emitted identical KIR. |
| Sanitizers | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan passed at `-O0` and `-O2`. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Formatting preserved KIR byte for byte. Thirty-one targeted frontend tests and 11 targeted KIR tests passed. The source compiler, CLI and coverage catalog package checks passed. |
| Public compiler matrix | Quickstart, modules and native strings passed `check` and produced matching file and stdout emissions for C++ and KIR. The library client built with both generated headers and matched the handwritten output. Ten paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` rejected missing reports and unsafe vouches while retaining existing output. |

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang and libclang 14.0.0, GCC
11.4.0 and Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from
`e6b445fac1e97967138475ca297cdf3b07f0d4b4`. Its executable SHA-256 was
`cf820978f9a99eff2f18ea41058da68f23f1301cd4c917eda3bdf69d692a7712`.
This revision updates the upstream CI workflow from the
[previous baseline](flat-map-inferred-chunks.md). The verification used
explicit libclang selection through `KENBI_LIBCLANG`, with library SHA-256
`7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.

```sh
export KENBI_LIBCLANG="<path-to-libclang>"
KIR_KENBI="<path-to-kenbi>" go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapNumericInference.*|Kenbi)$' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver "<path-to-pomec>" \
  --bindings "<path-to-pomeranian-bindings>" --kenbi "<path-to-kenbi>" \
  --report "<path-to-report.json>"
```

The report controls forwarded failing static positive controls unchanged.
On successful calls they omitted the report or added an unsafe vouch.
The frontend test skips LSan when it detects ptrace interference. The
standalone run used the Kenbi-checked CLI output compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and run
with `LSAN_OPTIONS=exitcode=23`.
