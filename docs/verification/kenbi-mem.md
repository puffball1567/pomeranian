# Kenbi verification of explicit Box allocation contracts

The fixture marks an integer Box and a string Box with `// @mem`. It also
copies the first string payload with `// @copy`, replaces the original owner
and leaves the block. The C++ reference uses `std::unique_ptr` for the same
operations.

| Check | Result |
| --- | --- |
| KIR and C++ output | Two marked declarations reach the same generated typed allocation helper. The unmarked replacement uses the ordinary Box constructor. |
| Ownership gate | Kenbi covered 42 reported function-name entries and verified all 12 modeled memory functions, including the allocation helper and the owning factory. An isolated mutation that abandoned the allocation produced `LEAK`. |
| C++ parity | Both executables printed `42` and exited with status 0. |
| Rejections | Eight cases stopped `emit` and `run` before native compilation. The previous output artifact was preserved. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit in the frontend and at both optimization levels for generated C++. At `-O2`, both the marked and unmarked fixtures made 10 allocations and 10 frees. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

Removing the resource metadata from the generated allocation produced
`UNKNOWN_RESOURCE`. The gate also rejects a checker report missing the known
leak finding or the verified allocation flow. These controls are passed only
to the static checker. The generated owner handles payload release automatically.

## Checker revision

The verified tool was a release build of Kenbi 0.1.3 at
`a4904057fae7ddc7533c46cb9bef37d60eb74958`, with SHA-256
`4450e6ec766f5974b0e3ee7971f7280849d68e6eed333f398e8a3b7490b3194f`.
The checker covered all 219 C++ frontend translation units before compilation,
with 707 reported function-name entries and zero Red results. The environment
was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

Focused KIR, checker and CLI tests passed, along with the RAII, copy, move,
owned-result, parameter-transfer, comment and compiler command regressions.
See the [JSON results](kenbi-mem.json) for hashes, flow results, diagnostics
and heap summaries.

```sh
python3 scripts/verify-kenbi-mem.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-mem.json
```
