# Typed collection fallback verification

`Map.getOr` and `mapGetOr` return a present value or the supplied fallback.
Fixed arrays, owning arrays and byte strings provide `atOr` and `readOr`.
`atOr` interprets negative indices relative to the end. `readOr` treats
negative indices as absent. All operands evaluate once in source order.
The [sequence guide](../cpp-sequence-access.md) and
[Map guide](../cpp-checked-value-methods.md) describe the API.

## Results

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | 1,026 signed-index cases and explicit empty-array, unsigned-maximum, evaluation-order and Map cases produced the same 7,200 output values. The cases include a present zero, empty and NUL values, and nested owning strings. |
| ASan and UBSan | Matched the C++ reference at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Matched the C++ reference at both optimization levels with no leaks or errors. A frontend smoke test produced byte-identical KIR with zero bytes and errors at exit. |
| Standalone LeakSanitizer | Matched the C++ reference at `-O2` with no diagnostics outside the ptrace-restricted sandbox. |
| Freestanding fixed arrays | The scalar fallback core compiled with `-ffreestanding -fno-exceptions -fno-rtti` and no undefined symbols. A hosted harness confirmed that the core returned `42`. |
| Rejected source and KIR | Nine invalid source calls were rejected before native compilation. KIR tests separately rejected wrong operands, wrong result types and unrelated type arguments. |

The frontend passed the mandatory Kenbi gate before native compilation
across 219 translation units and 714 reported function-name entries.
The gate reported zero modeled memory functions for the frontend. The
public `pomec check`, `build` and `run` smoke program separately passed
with six modeled and verified memory functions and zero Red findings.
The existing checked-value method and sequence access regressions passed
their selected example, effect-order and freestanding cases. Their in-sandbox
LSan cases were skipped on the ptrace diagnostic. The standalone LSan run
above covers the new fallback workload.

## Checker revision

Kenbi 0.2.0 was rebuilt from committed revision
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The binary SHA-256 was
`844cf1e1ef11038f878556dfe8a3f9fb2956f52d121db498ee62c8076f33c668`.
This revision extends `@refcheck` to values that carry pointers through
struct and class returns and copies. Its static cursor fixture reported
two `REF_INVALIDATED` findings and one `REF_UNPROVEN` finding. The compiler
command, reference-contract and returned-pointer regressions passed.

An existing false positive remains in the optional reference axis.
Both this revision and `bd1ad94dd04fb36040f0a51c336e8973f1047858` report
`REF_RETURN_UNDECLARED` for this owning return:

```cpp
#include <string>

// @refcheck
std::string copy_suffix(const std::string& text) {
  return text.substr(1);
}
```

`std::string::substr` constructs and returns a new owning string. The
minimal case reproduces directly in Kenbi with `--format=json` and
`-std=c++20`. A separate ASan/UBSan program checked that the returned
string survives destruction of a temporary input. A requested reference
check still blocks the affected build.

## Reproduce

Use Linux x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCollectionFallback' -count=1 -v -timeout=15m
go test -buildvcs=false ./kir ./internal/sourcecompiler \
  -run 'CollectionFallbackKIR|FreestandingSequenceBudgets' -count=1
```

The [machine-readable record](collection-fallback.json) identifies the
checker and compiler binaries, the input fixtures and the compared output.
