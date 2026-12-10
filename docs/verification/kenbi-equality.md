# Kenbi equality and strict lower-bound verification

`@invariant(left == right)` and `@invariant(left === right)` both lower to
two inclusive parameter orders. The example verifies matching literals,
argument forwarding in reverse order, a guard comparing a parameter to a
literal, an `if` guard, a `while` guard and an early return on inequality.
It also verifies strict constant lower bounds at the `uint32` maximum and
the `int8` minimum.

| Check | Result |
| --- | --- |
| KIR transport | Both equality declarations retained both orders. Strict bounds lowered to `4294967295` and `-128`. |
| Generated and handwritten C++ | Both printed `42` and exited with status 0 |
| Generated translation unit | Full ownership, bounds and initialization scope for 28 reported function-name entries |
| Invalid inputs | 11 cases failed both `emit` and `run` before native compilation. The prior output file was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2` |
| Valgrind Memcheck | The generated program and frontend reported 0 errors and 0 bytes in 0 blocks at exit |
| LeakSanitizer | Skipped because the runtime reported a ptrace restriction |

Kenbi must reject a separate static control for each direction of the
equality. A one-way guard, a disjunction that admits unequal arguments and
a stale guard after reassignment are all exercised. C++ emission expands
integer equality and inequality guards in callers that need the two
bounds. The expansion applies to variable and literal operands and
preserves the evaluation of expressions with side effects.

The verified checker was Kenbi 0.1.3 at
`f21584cde0dc028cde84a2a4557fe82af65af6f3`. It checked all 218 frontend
translation units, with 700 reported function-name entries. The focused
KIR tests, prior contract matrices, and public compiler-command and
workflow regressions passed. The run used
Linux amd64, Clang 14.0.0 and Valgrind 3.18.1. The checker SHA256 was
`fe7fdfea72c3e82b832e20672d5cdafa6a8c7a659d574ec79ac3cac42bca5d2c`.
See the [JSON report](kenbi-equality.json) for the cases and tool hashes,
and the [source guide](../source-koichiro-annotations.md) for the syntax.

```sh
python3 scripts/verify-kenbi-equality.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-equality.json
```
