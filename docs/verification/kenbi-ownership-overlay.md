# Kenbi verification of named Box ownership contracts

The fixture groups two Box parameter transfers and an owned result in one
`@contract`, uses another named contract for a factory, and checks an inline
`@moves` on a separate function in the same translation unit. The handwritten
C++ reference uses `std::unique_ptr` to transfer the same owners.

| Check | Result |
| --- | --- |
| Symbol binding | Kenbi verified all four named clauses and the inline move. Each report entry matched the generated function, parameter, declaration form and definition line. |
| Native gate | Ownership, bounds and initialization covered 41 reported function-name entries. All 10 modeled memory functions were verified. |
| Module and library paths | An imported function using a private annotated callee returned `42`. Library emission bound the contract to the renamed private C++ definition. |
| C++ parity | Both executables printed `42` and exited with status 0. |
| Optimized assembly | The named and equivalent inline clauses produced byte-identical Clang `-O2` assembly for this fixture. |
| Rejections | Twelve cases stopped `emit` and `run` before native compilation and preserved the previous output artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and at both optimization levels for generated C++. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The gate uses an isolated raw-pointer transfer as a static control for
`@contract`. Kenbi has to detect `USE_AFTER_MOVE` through the named contract
on an opaque callee. The gate also rejects missing clauses, mismatched
generated symbols and reports that lack implementation verification. The
rejected inputs and static controls are checked without native compilation
or execution.

## Checker revision

The verified tool was a release build of Kenbi 0.1.3 at
`a4904057fae7ddc7533c46cb9bef37d60eb74958`, with SHA-256
`bd5236eec21d5727c393faa1070011eb12fbc724f6f13d14272a54e6d2d75e21`.
The checker covered all 219 C++ frontend translation units before compilation,
with 708 reported function-name entries and zero Red results. The environment
was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

See the [JSON results](kenbi-ownership-overlay.json) for contract reports,
artifact hashes, memory checks and the optimized assembly digest.

```sh
python3 scripts/verify-kenbi-ownership-overlay.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-ownership-overlay.json
```
