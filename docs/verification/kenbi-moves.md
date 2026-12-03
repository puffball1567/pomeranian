# Kenbi verification of Box ownership transfers

The fixture transfers two `Box<int64>` values through a forwarding
function. The consuming function reads the payloads and an ordinary
integer argument. An additional fixture transfers a Box through a
default-argument adapter.

| Check | Result |
| --- | --- |
| KIR and C++ output | Both Box parameters and both forwarding parameters carry `consume`. C++ uses by-value owners and `std::move`. |
| Kenbi contract report | Kenbi reported verified inline `@moves` contracts on the definition's `p0` and `p2` parameters. |
| C++ parity | Generated and handwritten C++ printed `42` and exited with status 0. The default-argument fixture also printed `42`. |
| Native gate | Ownership, bounds and initialization covered 32 reported function-name entries. All nine modeled memory functions were verified. |
| Rejections | Nine cases blocked both `emit` and `run` before native compilation. An existing output artifact was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit at both optimization levels. The two extra heap allocations observed at `-O0` were both freed. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The rejection matrix covers misspelled names, scalar parameters, repeated
contracts, use after transfer, transferring the same value twice and
missing or invalid checker evidence. One static control confirms that the
selected checker recognizes use after a C++ RAII move. Rejected inputs and
static controls were never compiled or run.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`3f45850624e8407a42bdfa59a53bb874323cc543`, with SHA-256
`1b823f52d7761f743fb99e9dbe725283c62c04dc85592646fc6030ab9e6e5a9e`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The focused KIR, checker and CLI tests passed, along with the
review-note, returned-pointer, pointer-nullability, compiler-command
and workflow regressions. See the [JSON results](kenbi-moves.json)
for fixture and tool hashes, diagnostics and memory checks.

```sh
python3 scripts/verify-kenbi-moves.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-moves.json
```
