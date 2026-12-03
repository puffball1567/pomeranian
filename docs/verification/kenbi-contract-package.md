# Kenbi verification of versioned ownership contracts

The fixture marks a named Box transfer with a package version and two C++
build requirements. One requirement matches a value and the other requires
that a macro be present. It moves a string Box through the source function
and compares the result with handwritten C++ using `std::unique_ptr`.

| Check | Result |
| --- | --- |
| KIR and C++ emission | The package name, version and both requirements survived lowering. Removing the package declaration changed only its generated C++ comment. |
| Build applicability | Kenbi reported both requirements satisfied at the generated declaration. The native compiler received the same definitions. |
| Native gate | Ownership, bounds and initialization covered 39 reported function-name entries. All eight modeled memory functions were verified. |
| Project and CLI | A project-supplied value and a separate `-D` presence flag jointly satisfied the contract. |
| C++ parity | Both executables printed `42` and exited with status 0. |
| Rejections | Ten cases stopped `emit` and `run` before native compilation and preserved the previous output artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and for generated C++ at both optimization levels. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

An unset requirement produced `CONTRACT_PACKAGE_UNVERIFIED` and a conflicting
definition produced `CONTRACT_PACKAGE_MISMATCH`. The gate rejected both.
It also rejected missing or inconsistent applicability metadata and a report
that claimed applicability despite the conflicting build flags. The recorded
version identifies the declaration. The applicability check covers the explicit
compile-line definitions.

## Checker revision

The verified tool was a release build of Kenbi 0.1.3 at
`d9e89722850ac13b8d838cfb2a9d7f87255e121e`, with SHA-256
`dbd015bbd59ed4cbea49a903a6e515916459364c4f0f9bf99d47c3aa91fa2984`.
The checker covered all 219 C++ frontend translation units before compilation,
with 709 reported function-name entries and zero Red results. The environment
was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

See the [JSON results](kenbi-contract-package.json) for report metadata,
rejections, input hashes and memory checks.

```sh
python3 scripts/verify-kenbi-contract-package.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-contract-package.json
```
