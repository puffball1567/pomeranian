# Kenbi Array reference contract verification

The source fixture reads two arrays under one `@preserves` annotation. It
updates an existing Box payload without moving its storage and extends a
different array under `@invalidates`. KIR retains the effects on the original
functions and on the two generated functions used when trailing arguments
are omitted. Both annotations require the reference-validity axis for the
generated C++ translation unit.

| Check | Result |
| --- | --- |
| Generated and handwritten C++ | Both printed `42` and exited with status 0. |
| Generated translation unit | File-wide ownership, bounds, initialization and reference checking covered 41 reported function-name entries. |
| Storage effects | Updating the payload in place passed. Vector growth, replacing a Box and forwarding through an invalidating call under `@preserves` reported `REF_NOT_PRESERVED`. |
| Rejections | Nine cases failed both `emit` and `run`. The output already on disk was preserved and the native compiler received no invocation. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind Memcheck | The generated program at both optimization levels and the frontend reported zero errors and zero bytes in use at exit. The generated program recorded 10 allocations and 10 frees at each level. |
| LeakSanitizer | The runtime reported a ptrace restriction, so the standalone check was skipped. |

The reference gate checks four negative controls. They exercise direct
invalidation, an invalidating call, and broken preservation promises on an
explicit parameter and on a receiver. All controls run only through static
analysis. A test proxy that removes the preservation findings causes both
`emit` and `run` to reject the checker.

## Checker revision

The verified checker was Kenbi 0.1.3 at
`f21584cde0dc028cde84a2a4557fe82af65af6f3`. Its SHA-256 was
`9e4dfef15496e70944d7366bcfc4820b90d65f4c09f3dcaa97b2b016b155197f`.
The same checker covered all 219 frontend translation units before
compilation, with 706 reported function-name entries and zero Red results.
Verification used Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.
The analysis-axis, source-comment, default-argument, compiler-command and
workflow regressions passed. The focused KIR, native gate and source-driver
unit tests also passed.

See the [JSON record](kenbi-reference-contracts.json) for the input and tool
hashes, exact results and test cases. See the
[source guide](../source-koichiro-annotations.md#array-reference-contracts)
for syntax and supported parameter types.

```sh
python3 scripts/verify-kenbi-reference-contracts.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-reference-contracts.json
```
