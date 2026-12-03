# Intrusive-list contract verification

Pomeranian accepts `@list` and `@drains` together on a verified scalar-result
`import cpp`. The fixture imports one native adapter for empty and four-element
read-only buffers. The adapter keeps the list private, saves each node's next
pointer and frees the node it just visited. Both imports share one annotated
C++ definition. See the [native import guide](../cpp-verified-imports.md#checking-an-intrusive-list-in-a-native-adapter).

## Results

| Check | Result |
| --- | --- |
| Generated C++ vs. handwritten C++ | Both printed `42` for the combined empty and four-element fixture. |
| Generated C++ under Kenbi | All 7 modeled implementations verified, including the native `sum_list` flow. Ownership, bounds and initialization covered the full translation unit. Zero findings and zero safety vouches. |
| Missing list declaration and missing release | Kenbi returned `CONTRACT_NOT_HONORED` at the drain in both checker-only controls. |
| Source and verification-report rejection | Ten cases stopped `emit` and `run` before the native compiler, including conditional release, reassignment of the saved link and a diagnostic reported on the wrong line. A pre-existing output file was preserved. |
| Generated C++ under ASan and UBSan | Passed at `-O0` and `-O2` with no diagnostics. |
| Generated C++ under Valgrind Memcheck | Passed at `-O0` and `-O2`. Each run showed 6 allocations, 6 frees, zero bytes reachable at exit and zero errors. |
| Generated C++ under standalone LeakSanitizer | Passed at `-O2` with exit status 0 and no diagnostics. The binary was rerun outside the ptrace-restricted sandbox. |
| C++ frontend under Valgrind Memcheck | The list fixture produced the same KIR as the ordinary invocation, with zero live bytes at exit and zero errors. |

Kenbi recognizes a release seen in a drain body. Pomeranian additionally
requires an unconditional loop at function scope, a saved next pointer,
an unconditional release of the current node and no pointer mutations
between those operations. The intermediate operations may accumulate
fixed-width scalar fields. The comparison covers the allocation-success
path in this hosted adapter, including empty input.

The neighboring `@counted_by`, `@unique`, `@returns_into`, pointer
nullability, numeric arena, compiler-command and workflow regression suites
also passed.

## Checker revision

Kenbi 0.2.0 was built in release mode from
`79b54d397f414e98f63806784702781e6f31882b`. The revision adds diagnostic
examples and documentation. It leaves the checker implementation unchanged
relative to `540d4289b72b79c6dfee06bed91acdde09acb5be`. The verification
used Linux x86_64, Clang 14.0.0, Go 1.26.10 and Valgrind 3.18.1.

The frontend gate checked 219 C++ translation units before compilation
with file-wide ownership, bounds and initialization scope in all 219 units.
Kenbi reported 711 function-name entries and zero modeled memory functions
for this frontend check. The adapter results above record the separate
generated-program check.

Run the verification with a built compiler bundle and Kenbi executable.

```sh
python3 scripts/verify-kenbi-list.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 79b54d397f414e98f63806784702781e6f31882b \
  --report /tmp/pomec-kenbi-list.json
```

The [JSON result](kenbi-list.json) records the tool and input hashes,
checker results, diagnostic locations and runtime checks.
