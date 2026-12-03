# Native byte-buffer resize verification

Pomeranian's verified `import cpp` accepts `@realloc(owner: result)` for
a native byte buffer with positive constant allocation sizes. The fixture
transfers ownership to the new pointer only after a successful resize.
On failure it keeps the original allocation and releases it after use.
See the [import guide](../cpp-verified-imports.md#checking-a-native-byte-buffer-resize).

The emitted C++ carries the native `@realloc` comment. The compiler
checks copies of both the frozen adapter and generated translation
unit with that marker disabled. In a separate static probe, Kenbi
reported `REALLOC_UNVERIFIED` for a premature use of the old pointer
with the marker disabled. The same probe produced no finding with
the marker present. The build requires the precise early-use and leak
findings in separate checker-only controls.

## Results

| Check | Result |
| --- | --- |
| Generated C++ and handwritten C++ | Both printed `42` with successful reallocation and `32` with forced failure. A test-only linker wrapper returned null from `realloc` to exercise the failure path deterministically. |
| Generated C++ under Kenbi | With the marker disabled, all 7 modeled memory functions verified. File-wide ownership, bounds and initialization covered 34 function-name entries. |
| Rejected cases | All 11 cases stopped `run` before native compilation and preserved the existing `emit` artifact. Cases include a zero-byte resize, inverted success handling, early use in an authoritative check copy and misleading checker locations. |
| ASan and UBSan | Passed with no diagnostics for success and forced failure at `-O0` and `-O2`. |
| Valgrind Memcheck | Passed at both optimization levels. Success had four allocations and four frees. Forced failure had three allocations and three frees. Every run reported zero live bytes and errors at exit. |
| Standalone LeakSanitizer | Passed at `-O2` for success and forced failure outside the ptrace-restricted sandbox. |
| C++ frontend under Valgrind Memcheck | Produced the same KIR with zero live bytes and errors at exit. |

The lock hand-off, contained jump and public compiler-command regression
suites also passed. The frontend's Kenbi gate ran in six shards covering all 219 frontend
translation units before compilation. The frontend-only check reported
712 function-name entries and zero modeled memory functions. The fixture's
generated program has the separate results above.

## Checker revision

The release checker was built from committed Kenbi 0.2.0 revision
`79b54d397f414e98f63806784702781e6f31882b`. The archive uses the
committed 51-directive inventory. Verification ran on Linux x86_64 with
Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

A separate `@verify(no_heap)` probe on a scalar C++ function returned
`unverified` with `UNSUPPORTED_EFFECT_MODEL` from the configured checker.

## Reproduce

```sh
python3 scripts/verify-kenbi-native-realloc.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 79b54d397f414e98f63806784702781e6f31882b \
  --report /tmp/pomec-checked-realloc.json
```

The [JSON record](kenbi-native-realloc.json) contains the input and tool
hashes, analysis scope, rejected cases and memory results.
