# Kenbi verification of exclusive C++ imports

The fixture applies `@unique(input)` and `@counted_by(input: count)` to
a read-only fixed scalar array binding and uses `@unique(input)` on a
second binding to the same C++ symbol. The generated wrappers pass
arrays of length four and zero to one frozen native definition. A
separate case declares `@unique` in Pomeranian and the count relation
in the native adapter.

| Check | Result |
| --- | --- |
| KIR and C++ output | Both imports retained the exclusive pointer name in KIR. The frozen native definition contains one `@unique` and one `@counted_by` directive. |
| Native result | Generated C++ and the handwritten reference both printed `42` and exited with status 0. |
| Generated instructions | With and without `@unique`, the fixture produced byte-identical `-O2` assembly. Its SHA-256 was `38ec731b2b73a58f5e46948d5b5a9374813b22bde8a939a6b86bc43a0c40d957`. |
| Native gate | Ownership, bounds and initialization covered 35 reported function-name entries. All seven modeled memory functions were verified. |
| Rejections | Six cases failed both `emit` and `run` before the native compiler received an invocation. The previous output was preserved. |
| ASan and UBSan | Clean at `-O0` and `-O2`. |
| Valgrind | Both generated executables and the frontend's invalid-placement path reported zero errors and zero bytes in use at exit. |
| LeakSanitizer | The runtime reported a ptrace restriction, so the standalone check was skipped. |

The adapter check reported `UNIQUE_ALIASED` for a native call receiving
the same pointer twice and `UNIQUE_ESCAPES` for passing a pointer to an
operation that retains it. Other rejections cover the wrong parameter,
invalid source placement, a repeated annotation and a checker report
missing the escape diagnostic. The gate uses isolated static controls for
aliasing and escape whenever an exclusive import is requested. The controls
and rejected inputs are never compiled or run as native programs.

## Checker revision

The verified tool was Kenbi 0.1.3 at
`3f45850624e8407a42bdfa59a53bb874323cc543`, with SHA-256
`986fb1572dc702d7f7593736ba80cd46a86dcd791b32f89ba04dc64a4ef4ac90`.
The checker covered all 219 C++ frontend translation units before
compilation, with 707 reported function-name entries and zero Red results.
The environment was Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.

The counted-import, reference-contract, source-comment, compiler-command
and workflow regressions passed alongside the focused KIR and driver tests.
See the [JSON results](kenbi-unique-import.json) for exact inputs, tool hashes
and sanitizer output.

```sh
python3 scripts/verify-kenbi-unique-import.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-unique-import.json
```
