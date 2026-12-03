# Kenbi verification of numeric array construction arenas

The annotated compiler builders reserve the final array buffer for the number
of literal elements. A temporary native arena owns that buffer while the
builder fills it through borrowed slots. The builder moves the populated
buffer into the resulting Array and destroys the arena. The arena header
uses automatic storage.

`@arena` uses the allocation family directly. `@arena_alloc` routes through
a concrete wrapper that declares a slot's lifetime relationship to the
arena. Both forms use the same family for a given element type.

| Check | Result |
| --- | --- |
| KIR and C++ | Four source literals retained their annotations. Kenbi recognized three concrete arena families and verified four construction paths. |
| Generated scope | File-wide ownership, bounds and initialization covered 68 function-name entries. Kenbi verified all 18 modeled memory functions. |
| Static controls | Kenbi reported `LEAK` when release was omitted and `BORROW_OUTLIVES_OWNER` when a borrowed slot was written after release. Both diagnostics were required for each of the four construction paths. Only Kenbi saw the altered code. |
| C++ parity | The generated and handwritten C++ both printed `42`. The fixture checks an empty literal, integer and floating values, the sign of negative zero and one evaluation of each call in the literals. |
| Larger input | A separate 1,024-element example composed both arena annotations with an `@variant` read. It printed `42` after verifying the length and the final element. |
| Build rejection | Seven source or report cases stopped both `emit` and `run` before native compilation and preserved the previous artifact. |
| ASan and UBSan | Zero diagnostics at `-O0` and `-O2`. |
| Valgrind | Zero errors and zero bytes in use at exit for the frontend and generated program. At `-O2`, annotated and ordinary literals both made five allocations and five frees and allocated 76,848 bytes. |
| LeakSanitizer | The standalone `-O2` retry printed `42` with no diagnostics outside the ptrace restriction. |

## Checker revision

The release checker was Kenbi 0.2.0 at
`540d4289b72b79c6dfee06bed91acdde09acb5be`. It passed all 219 frontend
translation units before compilation (711 function-name entries, zero Red).
The compiler command suite and the `@escapes` and `@variant` regressions
also passed. The environment was Linux x86-64 with Clang 14.0.0 and
Valgrind 3.18.1.

The [JSON results](kenbi-arena.json) contain binary fingerprints, verified
flows, static diagnostics, rejection cases and memory results.

```sh
python3 scripts/verify-kenbi-arena.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision 540d4289b72b79c6dfee06bed91acdde09acb5be \
  --report build/kenbi-arena.json
```

For the LeakSanitizer retry, the same driver and checker emitted the fixture.
Clang built it with `-O2 -g -fsanitize=leak -fno-pie -no-pie`. It ran outside
the ptrace restriction with `LSAN_OPTIONS=exitcode=23`.
