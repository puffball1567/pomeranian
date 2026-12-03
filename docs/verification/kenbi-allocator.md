# Kenbi verification of the Box allocator family

The fixture marks a string Box and an integer Box with `// @allocator`.
It moves the string Box into a consuming function, replaces the integer
Box and uses a third Box marked `@mem`. The handwritten C++ reference uses
owning `std::unique_ptr` values for the same operations.

| Check | Result |
| --- | --- |
| KIR and C++ output | Two marked declarations use the named allocation path. The separate `@mem` declaration uses its existing path. |
| Allocator report | Kenbi recorded `kir_box_family_allocate` as the allocation operation and `delete` as the matching release for the generated family. |
| Native gate | Ownership, bounds and initialization covered 43 reported function-name entries. All 13 modeled memory functions were verified. |
| Static release cases | Kenbi accepted `delete` and reported `WRONG_DEALLOCATOR` for `free` on a separate allocation from the same generated family. |
| C++ parity | Both executables printed `42` and exited with status 0. |
| Rejections | Nine cases stopped `emit` and `run` before native compilation and preserved the previous output artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and for generated C++ at both optimization levels. At `-O2`, the program made six allocations and six frees with or without `@allocator`. |
| LeakSanitizer | The runtime reported a ptrace restriction and the standalone check was skipped. |

The release examples were checked using a copy of the emitted translation
unit. Neither release control was compiled or executed. The successful
program releases the payload automatically on reassignment or destruction.
The JSON report includes the heap summary from the same example with the
allocator annotation removed.

## Checker revision

The verified tool was a release build of Kenbi 0.1.3 at
`d9e89722850ac13b8d838cfb2a9d7f87255e121e`, with SHA-256
`089b33011db152d817f1d5624ed1d3d520d808a9c250362861b2b251aea11f37`.
The checker covered all 219 C++ frontend translation units before compilation,
with 709 reported function-name entries and zero Red results. The environment
was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

See the [JSON results](kenbi-allocator.json) for the reported allocator,
rejection cases, input hashes and heap summaries.

```sh
python3 scripts/verify-kenbi-allocator.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-allocator.json
```
