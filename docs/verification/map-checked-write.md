# Checked conditional Map writes

`insertIfAbsent` inserts an entry only when the key is absent. `replace`
updates an entry only when it is present. `exchange` always stores the new
value and reports whether a previous entry existed. On a miss, its `previous`
field has the value type's zero value. All three return an owning Map in
`value`. [Method contracts](../cpp-checked-value-methods.md#map-methods)

The generated C++ stages the receiver, key and value once in that order.
It uses `try_emplace` for conditional insertion and exchange, and `find` for
replacement. For exchange, a successful insertion transfers the staged new
value. On a hit, `try_emplace` leaves it available, so the old payload can
move into `previous` before the new value is installed. Stable inputs can
be borrowed. A direct self-assignment can move the receiver into the update
when the other operands cannot observe its old contents.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 1,077 output fields agreed. The reference used `std::map` with explicit membership checks over 64 key/value pairs, plus narrowed integers, boolean keys, null callables, binary strings and nested owning arrays. |
| Evaluation and ownership | Receiver, key and value expressions ran once in source order on hits, misses and discards. Computed payloads transferred on both exchange paths. Results preserved the earlier Map and its payloads. Seven invalid source forms produced diagnostics. |
| Runtime memory | Clang and GCC passed with UBSan at `-O2`. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Each Valgrind run reported 2,323 allocations, 2,323 frees, zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 231 frontend translation units and 756 reported function-name entries. The generated fixture had 63 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| CLI | `pomec emit`, `check`, `build` and `run` passed. The public command matrix rejected Red on ten paths. |

Regressions covered existing Map editing and selection, array set operations,
checked self-assignment, the source-to-C++ pipeline and the CMake build of
the new frontend unit. In-sandbox LSan subtests skipped on the ptrace
diagnostic. The standalone run covers the checked-write fixture.

## Self-assignment probe

The `-O0` workload filled a Map with 128 integer keys and long string values.
It ran 64 exchanges and assigned each returned Map back to the receiver. Both
variants printed `128`. The control copied the receiver at each exchange
instead of moving it into the staged result. Other code was identical.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy receiver | 16,776 | 1,003,577 |
| Reuse receiver | 328 | 95,897 |

Receiver reuse avoided 16,448 allocations (98.0%) in this workload. Both
paths finished with zero live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from the verified
`3c168d25d2c67392883c91e215f1eb905cb1f3fe` archive. The checker SHA-256 was
`ab7fbe9ef858fb7cb0747c23ebd1b2e8ac41140d91b02ad180a1548d7cc0eff2`.
This pins verification to the committed sources. Concurrent reference-counting
IR edits in the Kenbi working tree were outside this verification build.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendMapCheckedWrite' -count=1 -v -timeout=20m
go test -buildvcs=false ./kir -run '^Test(MapCheckedWrite|CPPCheckedAssignmentMoves)' -count=1
```

The [machine-readable record](map-checked-write.json) includes fixture and tool
identities, output comparisons, memory counts and public command checks.
