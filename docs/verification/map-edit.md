# Checked Map editing verification

`take(key)` and `clear()` preserve the receiver. On a hit, `take` extracts
one node from an independent table, moves its value into the checked result
and returns the remaining table. A miss returns the value type's zero value and
the unchanged contents. `clear` evaluates the receiver once and creates an
empty Map of the same type without copying its entries. [Map methods](../cpp-checked-value-methods.md#map-methods)

## Results

| Check | Result |
| --- | --- |
| Handwritten C++ differential | An independent `std::map` implementation agreed on all 4,663 output fields. Cases include 515 signed keys, unsigned boundaries, boolean keys, binary strings, nested owning values, a present zero and a present empty payload. |
| Evaluation and rejection | Receiver and key effects ran once in order on hits, misses and discarded calls. Nine invalid source calls and seven malformed KIR forms were rejected. |
| Native compilers and sanitizers | Clang and GCC agreed with the reference under UBSan at `-O2`. Clang ASan/UBSan at `-O0` and `-O2` reported no errors. Standalone LeakSanitizer matched the reference at `-O2` outside the ptrace-restricted sandbox. |
| Valgrind Memcheck | The differential at both optimization levels used 8,288 allocations and 8,288 frees, with zero errors and zero live bytes at exit. The frontend produced byte-identical KIR with zero errors and zero live bytes at exit. |
| Public CLI | `pomec check`, `pomec build` and `pomec run` passed. Both executable paths returned the expected output `42`. |
| Allocation probe | At `-O0`, building a 128-entry Map and evaluating `table.clear().size` 64 times had the same 135 allocations and 83,752 allocated bytes as the control using `new Map<int64,int64>().size`. Both printed `128` and had zero errors and zero live bytes at exit. |

Kenbi ran before native compilation. The frontend gate checked 223 translation
units and 724 reported function-name entries. The generated differential had
55 entries covered for ownership, bounds and initialization, six modeled
memory functions verified, zero Red findings and zero unsafe vouches.

Focused KIR regressions, source Map selection, collection fallback, sequence
replacement, compiler commands and the coverage report tests passed. An
additional full `kir` run reported failures in existing test paths outside
Map editing, including rejection of `std::_Exit` in fail-stop fixtures, and
reached its ten-minute timeout. The focused run skipped LSan subtests on the
sandbox's ptrace diagnostic. The separate LSan result above covers the new
Map workload.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built from commit
`1686e14292e96c52175e969286cd3b7f88b5fc6e`. The checker SHA-256 was
`848c296443e0e9b58fa87f6adc0603fd45bcd1db10a0096416897ed399b205c6`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendMapEdit' -count=1 -v -timeout=20m
go test -buildvcs=false ./kir -run '^TestMapEditKIR$' -count=1
```

The [machine-readable record](map-edit.json) captures tool, input and result
identities.
