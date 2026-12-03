# Array callback result context verification

A typed `map` result supplies its element type to inline arrows on fixed and
owning arrays, including `Array<Box<T>>` payload mapping. Reduction uses its
accumulator type, `forEach` supplies `void`, and `arrayBoxTransform` supplies
the payload type. The fixture includes typed and inferred parameters, a
captured string, narrow integers, record fields, and ordered callback effects.
[Pomeranian fixture](../../internal/cppfrontendtest/testdata/array_arrow_result.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/array_arrow_result_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 16 stdout lines (184 bytes) matched, with empty program stderr. The output includes one seed evaluation, reverse traversal with original indices, and the Box values before and after transformation. |
| Explicit type equivalence | A separate fixed `map` example emitted byte-identical KIR and C++ with an inferred or explicit `uint8` callback result. Formatting preserved its KIR. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 775 reported function-name entries. Generated C++ reported 90 entries, zero Red and zero unsafe vouches. Kenbi fully verified six of seven modeled memory functions. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`, and Clang ASan/UBSan passed at `-O0` and `-O2`. Full Valgrind recorded 19 allocations, 19 frees, zero live bytes and zero errors at each optimization level. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on success and rejection. The accepted source made 28,441 allocations and frees and emitted identical KIR with and without instrumentation. The range rejection made 499 allocations and frees and emitted no KIR. |
| CLI and regressions | `pomec emit`, `check`, `build`, `run` and `fmt` passed. Nineteen targeted frontend tests passed, covering earlier arrow inference, callback overloads and borrowed callback transport in addition to the new cases. |

Six rejected cases cover a narrow literal outside its range, a conflicting
explicit callback result, a mismatched fold result or seed, a non-call
`forEach` expression, and a non-boolean filter predicate.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and Valgrind
3.18.1. Kenbi 0.2.0 was built in release mode from the verified commit
`1d8dbac181bfd80f06a0f7567c7a049cf0aeba23`. The executable SHA-256 was
`e444140e02c4efe286e59440c1fbf0f4f0415d211ef05b0c0a015a058c64b886`.

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendArrayArrowResultContext' -count=1 -v -timeout=30m
```

The test skips LSan when the runtime reports ptrace interference. The separate
LSan run compiled the Kenbi-checked CLI output with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
