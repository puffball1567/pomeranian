# Checked array range replacement

`replaceRange(start, count, items)` returns the edited array in `value`.
`exchangeRange` also returns the removed range in `value` and the edited
array in `rest`. Both return `ok`. The replacement is a fixed or owning
array of the receiver's exact element type. The start and count may use
different fixed-width integer types. An invalid range returns `ok: false`
with the original contents and an empty removed range for `exchangeRange`.
[Array method contracts](../cpp-checked-value-methods.md#array-methods)

The generated C++ stages the receiver, start, count and replacement in that
order, then validates the input range and resulting length. It overwrites
the overlap in place and shifts the suffix only when the length changes.
Stable replacement operands can be borrowed through the edit. Private
temporaries can transfer their elements. When a direct self-assignment
also reads the old receiver, that receiver remains available through
argument evaluation.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 4,707 output fields matched. The test used 173 signed start/count pairs, each with replacement lengths 0, 2 and 5. It also covered maximum unsigned operands, zero-length input, exact element order, booleans, nested arrays, embedded byte values and a receiver used as its own replacement. |
| Source and KIR | Nine invalid forms produced diagnostics. Generic integer bounds, contextual literals, spreads, static-key method calls, once-only argument evaluation, and direct self-assignment passed. |
| Dynamic checks | Clang and GCC matched the reference under UBSan at `-O2`. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Each Valgrind run reported 6,081 allocations and frees, zero live bytes at exit and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 226 frontend translation units and 737 reported function-name entries. The generated fixture had 65 reported entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| CLI | `pomec emit`, `check`, `build` and `run` passed on the new workload. The public command matrix also exercised file and stdout emission, library output, and Red rejection. |

Focused regressions covered insertion and removal, checked self-assignment,
fixed and owning range edits, the KIR array validator/emitter, and the
public compilation path. In-sandbox LSan subtests skipped after the runtime
reported its ptrace restriction. The standalone run covers this range
replacement fixture.

## Same-length replacement probe

The `-O0` workload filled an array with 128 copies of
`word-0123456789abcdefghijklmnopqrstuvwxyz` and replaced four elements at a
time for start positions 0 through 63. The replacement was a stable array
of four copies of `replacement-abcdefghijklmnopqrstuvwxyz`. Each result was
assigned back to the receiver. The C++ control erased the entire selected
span and inserted the same replacement at the returned iterator. Both printed
`128`.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Erase and insert control | 399 | 100,604 |
| Overwrite the overlap | 143 | 90,620 |

The overwrite path removed 256 allocations (64.2%) in this workload.
Both paths finished with zero live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. The release build of Kenbi 0.2.0 used the committed
`facefe6c272334593a5ef124db1aac88d5a3afd8` archive. Its SHA-256 was
`0a54215f763db4e24cfc4e5e6955ab81412b2c5a7d3e8f39458b6fa4ff308cc7`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendCheckedArrayReplaceRange' -count=1 -v -timeout=25m
go test -buildvcs=false ./kir \
  -run '^Test(DynamicReplaceRange.*|CPPCheckedAssignmentMoves)$' -count=1
```

The [machine-readable record](checked-array-replace-range.json) includes the
fixture, checker and artifact identities and the observed memory counts.
