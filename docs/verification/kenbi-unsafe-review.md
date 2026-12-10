# Native release review verification

Pomeranian accepts `// @unsafe(free(storage))` on a checked C++ import
with one direct release of the named pointer. The generated C++ keeps
the review comment. Kenbi verifies the frozen adapter and the generated
translation unit with the review marker disabled. The marked adapter
must report `STALE_UNSAFE` at the release and no safety vouches.
The [import guide](../cpp-verified-imports.md#reviewing-a-native-release)
describes the source form.

## Results

| Check | Result |
| --- | --- |
| Generated C++ and handwritten C++ | Both printed `42`. The `std::free` variant and a separate adapter combining `@unsafe` with `@realloc` also printed `42`. |
| Kenbi on generated C++ | All 7 modeled memory functions verified. File-wide ownership, bounds and initialization checks covered 34 reported function-name entries. The marked output reported `STALE_UNSAFE` on the release line with zero vouches. |
| Rejected cases | All 9 cases blocked `run` before native compilation and preserved the existing `emit` artifact. Cases include double release through an alias, use after release, missing or misplaced diagnostics and double release in the generated translation-unit check. |
| ASan and UBSan | Passed at `-O0` and `-O2` with no diagnostics. |
| Valgrind Memcheck | Passed at both optimization levels with zero live bytes and errors at exit. The frontend also produced identical KIR with zero live bytes and errors. |
| Standalone LeakSanitizer | Passed at `-O2` outside the ptrace-restricted sandbox, using byte-identical generated C++. |

The frontend passed Kenbi in six shards covering all 219 translation units
before compilation. That check reported 712 function-name entries and
zero modeled memory functions. The compiler command suite, native
reallocation and distinct-object suites, and focused KIR and compiler
integration tests passed with the same checker.

## Checker revision

Kenbi 0.2.0 was built from committed revision
`bd1ad94dd04fb36040f0a51c336e8973f1047858`. The binary SHA-256 was
`2bc6990324a7b1daf70e31e97a6bf9bd45a92ec1888758936696b836bf1482d5`.
On a static double-release probe, Kenbi reported `DOUBLE_FREE` with the
marker disabled. The same probe with the marker enabled had one safety
vouch and an exit status of 0. The build gate requires the check with
the marker disabled. Verification used Linux x86_64, Clang 14.0.0,
Go 1.26.10 and Valgrind 3.18.1.

The configured profile probe for `@verify(no_heap)` returned
`accepted: false` with `UNSUPPORTED_EFFECT_MODEL` for C++. The
[annotation inventory](../koichiro-annotation-progress.md) tracks
`@verify` as pending.

## Reproduce

```sh
python3 scripts/verify-kenbi-unsafe-review.py \
  --driver /path/to/pomec \
  --kenbi /path/to/kenbi \
  --kenbi-revision bd1ad94dd04fb36040f0a51c336e8973f1047858 \
  --report /tmp/pomec-unsafe-review.json
```

The [JSON record](kenbi-unsafe-review.json) contains tool and input hashes,
verification counts, rejection cases and memory-test results.
