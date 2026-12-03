# Stable array deduplication and set operations

`distinct`, `distinctBy`, `union`, `intersection` and `difference` return
owning arrays in first-occurrence order. They accept fixed and owning
inputs. Direct comparisons use the Map key families and exact element types.
`distinctBy` accepts a copyable payload and calls a typed key function once
per element, including duplicates. [Collection contracts](../cpp-collection-methods.md#deduplication-and-set-operations)

Native hash tables track membership while the compiler writes results in
input order. Native enum keys use their underlying values. Intersection
removes each accepted key from its membership table. Difference reuses the
exclusion table to track values already emitted. Stable read-only operands can
be borrowed, and private copies or temporaries can transfer their payloads.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 512 output fields agreed. The reference used linear membership checks on 64 input pairs and additional mixed fixed/owning shapes, empty arrays, booleans, narrow integers, nested values and binary strings. |
| Callback and operand order | The source fixture covered an indexed callback, an integer-constrained generic key, a borrowed stateful receiver and an explicit null fallback. Effects ran once and in source order, including on discarded calls. Ten invalid inputs produced diagnostics. |
| Runtime memory | Clang and GCC passed with UBSan at `-O2`. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Both Valgrind runs reported 3,420 allocations and frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 230 frontend translation units and 755 reported function-name entries. The generated fixture had 72 entries, eight verified modeled memory functions, zero Red and zero unsafe vouches. |
| CLI | `pomec emit`, `check`, `build` and `run` passed. The public command matrix rejected Red on ten paths. Missing reports and unsafe vouches blocked `check`, `build` and `run`. |

Regressions covered array pairing and grouping, native reference imports,
the general source-to-C++ pipeline, KIR callback and native enum key lowering,
and the CMake build of the new checker unit. In-sandbox LSan subtests skipped
on the ptrace diagnostic. The standalone run covers this feature fixture.

## Stable input probe

The `-O0` workload applied `union` and `intersection` to an owning array of
128 copies of `set-value-0123456789abcdefghijklmnopqrstuvwxyz`, using the same
array as both operands at each call. Both variants printed `11`, encoding
one distinct value for each operation. The control replaced four `const auto&`
input bindings with `const auto` to copy those operands before processing.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy inputs | 664 | 131,980 |
| Borrow stable inputs | 148 | 91,532 |

Borrowing avoided 516 allocations (77.7%) in this workload. Both paths ended
with zero live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`. The checker SHA-256 was
`03e0924db37e49c976ba22abcbac30826b83e218aa7f325df1f93c33c7366502`.
Compared with the previous verified revision, this commit updates the MCP
interface and documentation while retaining the native checker sources. The
frontend, generated-code and public CLI gates were run with the new build.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArraySetOperation' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir -run '^Test(ArraySet|ArrayDistinct|ArrayNativeEnumSet)' -count=1
```

The [machine-readable record](array-set-ops.json) includes fixture and tool
identities, output comparisons, memory counts and public CLI cases.
