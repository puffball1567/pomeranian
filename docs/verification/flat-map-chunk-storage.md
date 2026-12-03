# FlatMap chunk storage transfer

An owning `flatMap` result takes over the storage of its first nonempty
owning chunk. Later chunks transfer elements into the result with move
iterators. Fixed chunks append to the result, including when the compiler can
reserve an exact capacity. The transfer consumes the private callback
result at each iteration. The input and captured values retain their
ordinary value or borrow semantics.

[Pomeranian fixture](../../internal/cppfrontendtest/testdata/flat_map_chunk_storage.kirsrc)
and [handwritten C++ reference](../../internal/cppfrontendtest/testdata/flat_map_chunk_storage_reference.cpp).

| Check | Result |
| --- | --- |
| Handwritten C++ comparison | All 14 stdout lines (606 bytes) matched and program stderr was empty. The comparison covers callback order, initially empty chunks, fixed and owning string chunks, retained nested captures, borrowed Box payloads, empty fixed input and `std::vector<bool>` elements. |
| Allocation comparison | The `-O2` fixture used 77 allocations and 79,621 cumulative allocated bytes, compared with 94 allocations and 80,254 bytes with the previous chunk handling restored. Both versions passed Kenbi, matched the C++ reference and had zero live bytes at exit. |
| Kenbi | File-wide ownership, bounds and initialization passed for 235 frontend translation units and 784 reported function-name entries. The generated C++ had 82 entries, zero Red and zero unsafe vouches. Six of seven modeled memory functions were verified. The remaining flow lists `push_back` at the trusted frontier. |
| Runtime memory | Clang and GCC UBSan passed at `-O2`. Clang ASan/UBSan and full Valgrind passed at `-O0` and `-O2`. Valgrind counted 77 allocations and 77 frees at each optimization level, with zero live bytes and zero errors. Standalone LSan passed outside the ptrace-restricted sandbox. |
| Frontend memory | Full Valgrind found zero live bytes and zero errors on both paths. The accepted source made 32,401 allocations and frees with identical KIR output under instrumentation. A Box callback with the wrong payload type was rejected with 1,088 allocations and frees and no KIR output. |
| Compiler regressions | Twenty-one targeted frontend tests and 25 targeted KIR tests passed. The native Box-array matrix also passed with Clang, GCC, ASan, UBSan and Valgrind. The allocation contract test covered 128 Box-array lifecycles. Formatting preserved KIR byte for byte. |
| Public compiler matrix | Quickstart, modules and native strings passed `check` and produced matching C++ and KIR output for file and stdout emission. The checked library client built with both generated headers and matched the handwritten result. Ten public paths rejected Red. C++ emit, KIR emit, `check`, `build`, `run` and `test` each rejected missing reports and unsafe vouches while preserving existing output. |

The allocation comparison rebuilt the same emitted C++ with only the
chunk append loops restored. Ordinary `flatMap` used a const chunk copy
range and Box `flatMap` moved each element with `push_back`. Both builds
used Clang `-O2` and the full Valgrind leak check.

## Checker and reproduction

Verified on Linux x86-64 with Go 1.26.10, Clang 14.0.0, GCC 11.4.0 and
Valgrind 3.18.1. Kenbi 0.3.0 was built in release mode from revision
`eb727e4411b971001560fbf10b70ade08c698f76`. Its executable SHA-256 was
`bc4938b73d73f0dfcfd185ecd123232faeb1d72478f99819c548c8c66ecfb4be`.
The release updates the reported version through `kenbi.nimble`.
The checker source and JSON, annotation, native borrow and target contracts
match the [previous verified revision](flat-map-select-context.md).

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(FlatMapChunkStorage|OwnedArrayMapAllocations|Kenbi)$' -count=1 -v -timeout=30m
python3 scripts/verify-compiler-commands.py --driver <path-to-pomec> \
  --bindings <path-to-pomeranian-bindings> --kenbi <path-to-kenbi> \
  --report <path-to-report.json>
```

The report-rejection controls forwarded failing positive controls unchanged.
For a successful Kenbi report they either removed the report or added an
unsafe vouch. These checks execute no invalid native programs.

The frontend test skips LSan when the runtime reports ptrace interference.
The standalone check used the Kenbi-checked CLI output compiled with
`clang++ -std=c++20 -O1 -gdwarf-4 -fno-pie -no-pie -fsanitize=leak` and ran it
with `LSAN_OPTIONS=exitcode=23`.
