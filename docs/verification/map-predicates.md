# Map predicate operations

`filter` returns the matching entries. `partition` returns independent
`accepted` and `rejected` Maps from one traversal. Both call typed boolean
predicates with the value and an optional key. Callbacks use value parameters
and may capture immutable copyable values. See the
[source contract](../cpp-checked-value-methods.md#map-methods).

The C++ emitter stages the receiver, callable and captures in source order.
The callback expression is evaluated even for an empty Map. Each entry is
passed to the already-evaluated callable once in unspecified traversal order.
The filter erases rejected elements from its private table. Partition
extracts the rejected nodes into a second table without copying their keys or
payloads. An eligible direct filter self-assignment reuses the destination's
table. An effectful callback expression that reads the old Map preserves it
until assignment completes.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 828 fields agreed with an independent `std::map` reference. The matrix used 12 thresholds and eight keys, including all-match, mixed and no-match cases. Additional cases covered effect ordering, empty/discarded results, a captured generic integer key, and independent nested string storage. |
| Frontend and KIR | Both operations were emitted as KIR and validated. Eight invalid source shapes were rejected without execution. KIR tests additionally checked result shape, capture types and the storage reuse guard. |
| Kenbi | File-wide ownership, bounds and initialization covered 232 frontend translation units and 759 reported function-name entries. The generated fixture had 58 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. The handwritten unit had six reported function-name entries and zero findings. |
| Runtime memory | Clang and GCC passed UBSan at `-O2`. Clang ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Each Valgrind run reported 2,492 allocations and frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| CLI | `pomec emit`, `check`, `build` and `run` passed for the fixture. Public command smoke tests separately rejected Red on ten paths. |

The regression batch covered Map edits and key selection, integer-key Map
generics, array grouping and set operations, checked self-assignment and the
source-to-C++ pipeline. In-sandbox LSan tests skipped on the runtime's ptrace
diagnostic. The standalone LSan run covers the Map predicate fixture.

## Checker and reproduction

Verification used Linux x86-64, Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from commit
`3c168d25d2c67392883c91e215f1eb905cb1f3fe`. The executable SHA-256 was
`4f12a144d72adcf02fb189e1ddc94e5486e666cb7d38d059ef673781d2b2b934`.
The build used the committed archive. Concurrent reference-counting edits in
the Kenbi checkout were outside that build.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendMapPredicate' -count=1 -v -timeout=20m
```

[Machine-readable result](map-predicates.json)
