# Kenbi source-comment verification

Pomeranian attaches standalone `// @...` annotations to the following
supported declaration, assignment or block. Generated C++ carries the
corresponding Kenbi directives with the emitted parameter names. The
[annotation guide](../source-koichiro-annotations.md) describes the syntax.

| Check | Result |
| --- | --- |
| KIR and C++ transport | `@invariant(value >= 10)` emits `// @invariant(p0 >= 10)`. Formatting CRLF input preserves both emitted artifacts. |
| Source modules | A comment after semicolonless type and constant declarations stays attached to a default-exported function through import. |
| Native imports | `// @kenbi` before `import cpp` requires a fresh native borrow check. Removing the contract from the adapter rejects emission. |
| Comment recognition | Prose comments, inline comments, block comments and annotation-like strings retain their ordinary meaning. |
| Rejections | Eight malformed or invalid programs fail both `emit` and `run`. The existing output is preserved and the native compiler is never invoked. |
| Frontend rejection path | Valgrind reports zero errors and zero bytes in use at exit for a comment with malformed trailing text. |

The rejection cases cover bare annotations, unknown and duplicate directives,
extra text, removed type and export declarations, a comment with no target,
and a real invariant violation. The invariant violation reports
`INVARIANT_NOT_MAINTAINED` from Kenbi. None of these cases executes a failing
native program.

## Native behavior and memory

The comment-based default-argument fixture and its handwritten C++
reference both printed `42` and exited with status 0. The generated unit
had 46 reported function-name entries and Kenbi verified all 12 modeled
memory functions. ASan and UBSan were clean at `-O0` and `-O2`.
Valgrind reported zero errors and zero bytes in use at exit for both
optimization levels and the frontend. Standalone LSan reported a ptrace
restriction and was skipped. See the [runtime results](kenbi-comments-runtime.json).

All seven source-contract verifiers passed, including the default-argument
fixture. The analysis-axis, public compiler-command and workflow regressions
also passed. The CMake source-inventory check and Clang configuration passed
with the default-argument contract implementation included.

## Checker revision

The release build was Kenbi 0.1.3 at
`f21584cde0dc028cde84a2a4557fe82af65af6f3`, with SHA-256
`8405938826d3e8d0956ad88f736fcd4907acff22a4a0c0516e416c33a147ef53`.
The frontend gate covered 219 translation units and 706 reported
function-name entries with zero Red results. The two updated module
translation units passed a fresh check before incremental compilation.
The verification used Linux x86-64, Clang 14.0.0 and Valgrind 3.18.1.
See the [JSON results](kenbi-comments.json) for source and tool hashes.

```sh
python3 scripts/verify-kenbi-comments.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-comments.json
python3 scripts/verify-kenbi-defaults.py \
  --driver build/pomeranian/pomec \
  --kenbi /path/to/kenbi \
  --report build/kenbi-comments-runtime.json
```
