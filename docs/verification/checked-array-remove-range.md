# Checked array range removal

`values.extractRange(start, count)` returns the removed elements in `value`
and the remainder in `rest`. `values.eraseRange(start, count)` returns the
remainder in `value` and skips allocating an array for removed elements. Both
return `ok`. They accept independently typed signed or unsigned integers.
Zero elements can be removed from any valid position, including the end.
Invalid positions or counts preserve the input contents.

The C++ lowering validates the start and count before narrowing either for
iterator arithmetic. It stages the receiver, start and count in source order.
Both results own their buffers. A direct self-assignment can transfer the
receiver's buffer when the other operands cannot observe the original value.
[Array method contract](../cpp-checked-value-methods.md#array-methods)

## Executed verification

| Check | Result |
| --- | --- |
| Handwritten C++ differential | All 2,671 output fields agreed. The workload covered 293 signed start/count pairs, the maximum unsigned start and count, empty ranges, element order, nested owning values, byte strings and boolean arrays. |
| Source and KIR checks | Operands evaluated once from left to right, including on misses and discarded results. The tests exercised integer-constrained generic parameters, direct self-assignment, wrong arities and unsupported types. |
| Runtime memory | ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Valgrind reported 2,994 allocations, 2,994 frees, zero live bytes and zero errors at both optimization levels. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 225 frontend translation units and 730 reported function-name entries. The generated differential had 60 reported entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| Public CLI | `pomec check`, `build` and `run` passed on the new workload. The public smoke matrices also passed for C++/KIR emission, executable builds, library outputs, run/test, target selection and help. |

Focused regressions exercised single-item and segment insertion, checked
self-assignment, element extraction, native borrow results and header discovery.
Sandboxed LSan subtests skipped on a ptrace diagnostic. The standalone LSan
result applies to the new range workload.

The full KIR suite remains open. It reported diagnostics on existing
failure-observation and public-boundary fixtures and reached its timeout in
an ownership/LSan group. The focused KIR array and assignment tests passed.

## Buffer reuse probe

The `-O0` workload filled an array with 128 long strings and assigned the
result of `words.eraseRange(i, 1).value` back to `words` for `i` from 0 to 63.
The C++ control replaced just the receiver move with a copy. Both produced `64`.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy control | 6,378 | 528,448 |
| Receiver reuse | 138 | 89,952 |

This workload made 6,240 fewer allocations (97.8%). Both runs ended with zero
live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from commit
`facefe6c272334593a5ef124db1aac88d5a3afd8`. The checker SHA-256 was
`d881e9c3dcfd67d054e4b8d8704f0f86376b9b37f7a3395ddc4ab92b3befcb32`.

The revision adds configured C function-pointer call analysis and validation
for external contract symbols and library packages. The reviewed changes
preserve the ordinary JSON report, source annotations, native borrow contracts
and target handling used by the current Pomeranian gate. The configured C++
effect-checking scope remains documented in
[the Kenbi integration guide](../koichiro-configured-safety.md).

The public command matrix rejected Red on ten paths. Separate report-envelope
checks confirmed that `check`, `build` and `run` rejected a missing report or
an unsafe vouch and preserved the previous executable artifact.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCheckedArrayRemoveRange' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(DynamicRemoveRange.*|CPPCheckedAssignmentMoves)$' -count=1
```

The [public smoke scripts](../../CONTRIBUTING.md#release-smoke-tests) describe
the CLI checks. The [machine-readable record](checked-array-remove-range.json)
includes tool and fixture identities, observable results and memory counts.
