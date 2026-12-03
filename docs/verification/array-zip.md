# Array pairing and splitting

`zip` pairs elements up to the shorter length. `zipExact` checks that the
lengths match and returns `{ok, value}`. Each result uses owning positional
pairs of the original element types. `unzip` splits positional pairs into
independently owned `left` and `right` arrays. All three operations accept
fixed or owning arrays. [Method contracts](../cpp-collection-methods.md#pairing-arrays)

The generated C++ stages operands left to right. It borrows stable inputs
while subsequent operands are read-only. A computed input or a snapshot taken
before an effectful operand can transfer its private elements. `zipExact`
checks the lengths before reserving pair storage. `unzip` can transfer both
fields of each privately held pair.

## Executed checks

| Check | Result |
| --- | --- |
| Handwritten C++ differential | 1,093 output fields agreed. The matrix covered 81 length pairs, along with mixed fixed and owning shapes, booleans, contextual empty inputs, generic exact pairing, nested owning values and strings with embedded bytes. |
| Evaluation and ownership | Both operands ran once in order on success, mismatch and discards. Reconstructing a Map from the columns of one pair snapshot preserved the associations. Ten invalid source forms produced diagnostics. |
| Runtime memory | Clang and GCC passed with UBSan at `-O2`. ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Valgrind reported 836 allocations, 836 frees, zero live bytes and zero errors at both optimization levels. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Kenbi | File-wide ownership, bounds and initialization covered 229 frontend translation units and 750 reported function-name entries. The generated fixture had 64 entries, six verified modeled memory functions, zero Red and zero unsafe vouches. |
| CLI | `pomec emit`, `check`, `build` and `run` passed on the fixture. The public command matrix also passed, including Red rejection on ten paths. |

The regression group covered Map pairs, array grouping and segmentation,
the general source-to-C++ pipeline, the KIR tuple and array validators,
and public command gates. The CMake target compiled the new frontend unit.
The focused LSan subtest skipped on the sandbox ptrace diagnostic. The
standalone LSan run covers this fixture.

## Stable input probe

The `-O0` workload paired an owning array of 128 long strings with itself
and split the resulting pair array. Both columns had 128 strings, and both
programs printed `256`. The control changed three stable input bindings from
`const auto&` to `const auto`, copying the two zip inputs and the unzip input.

| Generated code | Allocations | Allocated bytes |
| --- | ---: | ---: |
| Copy inputs | 1,168 | 166,112 |
| Borrow stable inputs | 653 | 128,224 |

Borrowing avoided 515 allocations (44.1%) in this workload. Both runs ended
with zero live bytes and zero errors.

## Checker and reproduction

Verification used Linux x86-64, Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and
Valgrind 3.18.1. Kenbi 0.2.0 was built in release mode from commit
`b2b71d60c0f997efdb4ea032b45048e22dbf8558`. The checker SHA-256 was
`cb7a4445fcf72b731e848a7908ebb10a2b68f1cec2c903317c127be86e3598e9`.
Kenbi commit `3c168d25d2c67392883c91e215f1eb905cb1f3fe` was reviewed during
verification. It updates the MCP integration and documentation and retains
the same native checker sources.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayZip' -count=1 -v -timeout=18m
go test -buildvcs=false ./kir -run '^Test(ArrayZip|MapPairs|Tuple)' -count=1
```

The [machine-readable record](array-zip.json) gives fixture and tool identities,
observed results and allocation counts.
