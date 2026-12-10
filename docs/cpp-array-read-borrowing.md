# Internal read borrowing for array transformations

Read-only array transformations can use a short internal const reference to
an already live input instead of copying it before constructing the result.
The returned value still owns its complete contents. Users keep the same
syntax, value semantics and automatic memory management.

This optimization applies to fixed/owning `flat`, fixed-array `slice`, `repeat`
and fixed-array `concat`. A variable or an ordinary record-field path rooted
in a variable can be read directly while the transformation constructs its
separate result. No reference is returned or stored beyond that operation.

```ts
function result(): int64 {
  const record = { rows: [[20, 22]] }
  const original = flat(record.rows)
  const changed = withElement(original, 0, 99)
  return changed[0] == 99 && original[0] == 20
    ? original[0] + original[1] : 0
}
```

The result remains 42. Borrowing the input avoids a redundant internal copy;
it does not share the returned array's writable storage with `record.rows`.
The [mixed-array example](../examples/dynamic-flat.kirsrc) also checks owning
results, named depths and independent changed values.

## Lifetime and evaluation boundaries

The emitter proves that the selected input remains a live value path for the
whole transformation. Calls, conditional roots, checked array reads/indices,
fields projected from temporary records and owner-bearing record projections
retain owning snapshots. These expressions can return private values; an
internal reference must not outlive their read or temporary lifetime.

For concatenation, every later operand must also be provably read-only before
an earlier operand can be borrowed. A later call, intrinsic, optional/indirect
call, generic overloaded operation or unknown expression keeps the earlier
snapshot. Foreign effect declarations are not alias or mutation proofs.
Operands continue to evaluate once, in source order. Empty repeat/slice results
still evaluate their input. Compile-time bounds are already validated constants;
these builders do not need a second general-purpose argument-staging wrapper.

Callback-based algorithms keep their existing snapshots: a callback may have
observable effects while visiting its input. No public ownership annotation,
manual lifetime operation, ABI, KIR opcode or source syntax changes. This is
an implementation optimization and earns no language-completion credit.

## Allocation evidence

The allocator probe uses 96–99-byte strings to avoid small-string storage.
Inputs are prepared before each observation; moving them into the generated
function does not count as a boundary copy. Results are checked in full and
released before checking that live allocations return to the input baseline.
Each workload runs for 64 cycles under Clang O0/O2 and GCC with UBSan.
The reference generator was built before changing the emitters, then given the
same source and checked frontend as the optimized generator.

| Workload | Reference allocations | Optimized allocations |
| --- | ---: | ---: |
| Slice four strings to two | 6 | 2 |
| Repeat one string four times | 5 | 4 |
| Concatenate two two-string arrays | 8 | 4 |
| Flatten a fixed 2×2 string array | 8 | 4 |
| Flatten owning rows of lengths 2, 0, 1 | 11 | 5 |
| Flatten two empty owning rows | 1 | 0 |
| Empty slice of a four-string array | 4 | 0 |
| Zero-count repeat of one string | 1 | 0 |
| **Total for these eight workloads** | **44** | **19** |

These are observed allocation counts for the exercised compiler/library
configuration, not a general speed multiplier or a portable total-heap bound.
Necessary result copies still allocate. Allocator interposition is tested
separately from ordinary ASan/UBSan and Valgrind value/lifetime workloads.

## Verification

`TestCPPArrayReadOperandProof`, `TestCPPArrayReadLowering` and
`TestCPPArrayReadSingleStaging` check stable paths, temporary exclusions,
unknown later effects and once-only staging. `TestCPPFrontendArrayReads`
compares 512 pairs across twelve types with handwritten Go: eight complete
fixed arrays and six owning arrays per type, including calls, record paths,
temporary fields, checked indices, conditionals and loops. Exact NaN payloads,
signed-zero bits and all string bytes are retained. Sixteen effect rows compare
trace `12345655` with eight calls when reached, zero otherwise.

Actual native modes, allocation probes, regressions and memory results are
recorded in [compiler verification](koichiro-compiler-verification.md).
