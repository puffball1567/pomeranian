# Kenbi verification of default argument contracts

The source program exercises constant defaults, copies of earlier arguments,
chained copies, a stronger lower bound on an omitted argument, an order
projected onto supplied arguments and equality with both arguments omitted.
It also records the execution of two effectful defaults to check that each
runs once in parameter order and that explicit arguments suppress them.

| Check | Result |
| --- | --- |
| KIR transport | The default wrappers retain the stronger lower bound, the projected order and both directions of equality. The fully defaulted equal arguments forward the same integer constant. |
| Generated and handwritten C++ | Both printed `42` and exited with status 0. |
| Generated translation unit | File-wide ownership, bounds and initialization checks covered 46 reported function-name entries. Kenbi verified all 12 modeled memory functions. |
| Rejections | All 10 cases failed both `emit` and `run`. The existing output was preserved and the compiler spy received no invocation. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind Memcheck | The generated program at `-O0` and `-O2` and the frontend reported zero errors and zero bytes in use at exit. |
| LeakSanitizer | The runtime reported a ptrace restriction, so the standalone check was skipped. |

Kenbi checks every original contract at the generated call, including those
whose operands are defaults. The pre-compilation gate requires a static
negative control where a generated wrapper passes a default below the
declared lower bound. The control is analyzed without native compilation or
execution. The rejection cases cover an invalid literal default, a computed
default with no proof of its bound, an invalid explicit value, a violated
projected contract and a strict comparison whose operands resolve to the
same argument.

The verified tool was Kenbi 0.1.3 at
`f21584cde0dc028cde84a2a4557fe82af65af6f3`. Its SHA-256 was
`58f4496dd81db5549b089eb946ecb35e9db0b20b4272d07ff24f421c60801af2`.
Before compiling the frontend, the same checker covered all 219 translation
units, with 705 reported function-name entries and zero Red results. The
run used Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1. The focused KIR,
native command, bootstrap and source-driver unit suites passed. The six
previous contract verifiers and the compiler and workflow command verifiers
also passed with this checker.

For inputs, diagnostics, tool hashes and memory output, see the
[JSON report](kenbi-default-contracts.json). For supported syntax, see the
[source guide](../source-koichiro-annotations.md).

```sh
python3 scripts/verify-kenbi-defaults.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-default-contracts.json
```
