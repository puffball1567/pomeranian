# Checked chunks and sliding windows

`chunks` builds consecutive chunks and includes a short final chunk.
`windows` returns full-width windows with a configurable stride. Both
return `{ok, value: Array<Array<T>>}` for fixed and owning arrays. Widths
and strides may use different fixed-width integer types. Validation maps
nonpositive sizes to zero before computing any offset or length.
[Method contracts](../cpp-checked-value-methods.md#chunking-and-sliding-windows)

The C++ lowering compares sizes at full width before narrowing. It reserves
the exact number of rows once that count fits the result container. A stable
receiver can remain borrowed while read-only width and stride expressions run.
With effectful or unknown operands, the lowering stages the input first.
`chunks` can move elements from that private buffer. Each
window has its own copies where windows overlap.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 3,754 output fields agreed. The matrix covered 726 length, width and step combinations, plus signed extrema, the unsigned maximum, fixed arrays, booleans, nested owning byte strings and generic integer parameters. |
| Evaluation and typing | Receiver, width and step each ran once in source order on successful, rejected and discarded calls. Overlapping rows retained independent values. Ten source inputs with invalid arity, types or lookup forms were rejected. |
| Runtime memory | Clang and GCC passed with UBSan at `-O2`. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Both Valgrind runs reported 6,311 allocations and frees, zero bytes in use at exit and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 228 frontend translation units and 743 reported function-name entries. The generated fixture had 66 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| CLI | `pomec emit`, `check`, `build` and `run` passed on the fixture. The public command matrix also passed, including Red rejection on ten paths. |

Regressions covered array grouping, checked range removal, fixed and owning
range edits, the general source-to-C++ pipeline, CLI gates and KIR validation.
The CMake target compiled the new source checker. In-sandbox LSan subtests
skipped on the ptrace diagnostic. The standalone run covers this fixture.

## Stable input probe

The `-O0` workload built an array of 128 copies of
`segment-0123456789abcdefghijklmnopqrstuvwxyz`. It called `chunks(4)` and
`windows(4, 4)` and produced `3232`, encoding 32 rows in each result. The
control copied the input at both calls by replacing two `const auto&` bindings
with `const auto`. The calls and output construction were otherwise identical.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy both inputs | 718 | 131,680 |
| Borrow stable inputs | 460 | 111,968 |

Borrowing avoided 258 allocations (35.9%) in this workload. Both paths ended
with zero live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from commit
`b2b71d60c0f997efdb4ea032b45048e22dbf8558`. The checker SHA-256 was
`346a8f768022040c925939f867024a167f8bdeb7eaf112956f3c860b6b01486e`.

The checker exited with `OverflowDefect` and an empty JSON stream when
analyzing a guarded `size_t` addition of the unsigned conversion of `INT64_MIN`.
A trace build places the failure in `scanDerefs` at the `abs(rc.value)` check
for a constant compound assignment in `frontend_c.nim`. The following
LP64 control reproduces the checker failure through static analysis alone:

```cpp
// @kenbi
// @spatial
// @initcheck
#include <cstddef>
#include <cstdint>

std::size_t advance(std::size_t current, std::size_t last) noexcept {
  const auto signed_step = (-9223372036854775807LL - 1LL);
  const auto step = static_cast<std::uint64_t>(signed_step);
  if (current > last || step > last - current) return current;
  current += static_cast<std::size_t>(step);
  return current;
}
```

The new lowering normalizes signed sizes before the unsigned arithmetic.
Both `INT64_MIN` and `UINT64_MAX` remain in the executed differential.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArraySegment' -count=1 -v -timeout=16m
go test -buildvcs=false ./kir -run '^TestArraySegment' -count=1
```

The [machine-readable record](array-segments.json) gives the fixture and tool
identities, observed memory results and public command checks.
