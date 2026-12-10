# Kenbi relational assignment verification

`@maintains` now checks assignments to the lower operand of an invariant
between parameters. The examples cover an inclusive relation, a strict
relation combined with a constant lower bound, and an updated value passed
to a second contract after a fresh guard.

| Check | Result |
| --- | --- |
| KIR transport | Inclusive order, strict order with a lower bound, and a lower-bound-only assignment survived lowering |
| Generated and handwritten C++ | Both printed `42` and exited with status 0 |
| Generated translation unit | Kenbi reported full ownership, bounds and initialization scope for 25 function-name entries |
| Invalid inputs | Nine cases failed both `emit` and `run` before native compilation. Existing C++ output was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2` |
| Valgrind Memcheck | The generated program and frontend each reported 0 errors and 0 bytes in 0 blocks at exit |
| LeakSanitizer | Skipped because the runtime reported a ptrace restriction |

Kenbi can retain an earlier guard's bound when a variable is updated and
then copied. Pomeranian emits reads of annotated, updated parameters as
typed value copies that carry no earlier bound into the checker. Guards
can establish fresh facts on a local copy. The gate independently tests
an assignment that breaks a strict relation and a copied value that
fails the stronger contract after an update.

## Checker revision

This run used Linux amd64, Clang 14.0.0, Valgrind 3.18.1 and Kenbi 0.1.3
built from commit `f21584cde0dc028cde84a2a4557fe82af65af6f3`. The checker
SHA256 was `0629ec4473933c4cc9071fdf0de4832332b483e2136127adb69b9ac81c9cdb99`.
All 218 frontend translation units passed with 700 reported function-name
entries. The focused KIR and CLI tests and the existing contract and
relation matrices passed. The compiler-command, project, native build and
workflow matrices also passed with this checker, including the native string
import cases and tests for incomplete scope, Red reports and unsafe vouches.

The revision includes the reference-validity axis. The
[axis report](kenbi-order-maintains-axes.json) records the file-wide
reference check on the reference and owning-vector examples, the
handwritten C++ comparisons, and the static controls. The older
`976432d` checker is used in that matrix to confirm that a checker
without the reference axis still rejects requests for it.

The [assignment report](kenbi-order-maintains.json) records input and
tool hashes and the diagnostic matrix. See the
[source guide](../source-koichiro-annotations.md) for supported assignments.

```sh
python3 scripts/verify-kenbi-order-maintains.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-order-maintains.json
```
