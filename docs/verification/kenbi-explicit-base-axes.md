# Explicit bounds and initialization markers

The source fixture uses `// @spatial` on a named function and
`// @initcheck` on a lexical block. They lower to `bounds` and
`initialisation` in KIR and can also be selected through the project and
CLI. The mandatory gate verifies both across the generated translation
unit for annotated and unannotated programs.

| Check | Result |
| --- | --- |
| Source and KIR | Both comments reached their enclosing functions. Project and CLI selections were retained together. |
| Gate scope | Ownership, bounds and initialization covered 23 reported function-name entries in the generated unit. Dropping either required axis caused both `emit` and `run` to reject the report. |
| Native behavior | Generated C++ and the handwritten quickstart reference both printed `42` and exited successfully. |
| Generated instructions | At `-O2`, the fixture and the same source with both marker lines removed produced byte-identical assembly. The assembly SHA-256 was `83abddf58bae28f3b867a46810e7d1452145178f318482f5035f73b4207ee255`. |
| ASan and UBSan | Clean at `-O2`. |
| Valgrind Memcheck | The generated program and frontend each reported zero errors and zero bytes in use at exit. |
| LeakSanitizer | The runtime reported a ptrace restriction, so the standalone check was skipped. |

The inventory was checked against the Kenbi source registry and the
selected binary's `strip` command. All 51 names matched, and the 13 direct
rows matched the Pomeranian parser. The upstream returned-reference C
fixture produced all seven expected static diagnostics. The annotation
and its source placement remain tracked in the
[inventory](../koichiro-annotation-progress.md).

## Checker revision

Kenbi 0.1.3 at `3f45850624e8407a42bdfa59a53bb874323cc543` was built from
the committed sources. Its SHA-256 was
`af5936d01879bb0384c6b7a67b996508fe1690f8c1b373fbe133d9a01fc43819`.
It checked every one of the 219 C++ frontend translation units before
compilation, with 706 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The reference-contract, comment, default-argument, compiler-command and
workflow regressions passed with the new checker. The historical
`976432d3064360050e8a3bfca5d5b001327be9aa` build exercises rejection of a
checker without the reference axis. See the [analysis results](kenbi-explicit-base-axes.json)
for the binary hashes and exact checks.

```sh
python3 scripts/verify-kenbi-axes.py \
  --driver build/pomeranian/pomec \
  --baseline-kenbi /path/to/baseline-kenbi \
  --reference-kenbi /path/to/current-kenbi \
  --report build/kenbi-explicit-base-axes.json
```
