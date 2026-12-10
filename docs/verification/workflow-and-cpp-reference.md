# Workflow commands, source annotations and C++ comparisons

Date: 2026-11-22. Version: **0.1.0-dev**. Native profile: Linux x86_64,
Clang C++20 and libstdc++. The checker was built in release mode from Kenbi
revision `976432d3064360050e8a3bfca5d5b001327be9aa`.

## Workflow and source checks

The public workflow matrix exercises tool-independent help, project creation
and overwrite protection, configured and missing tool probes, and mixed
passing and rejected test entries. File, standard-library and native-catalog
dependencies come from compiler resolution. Formatting retains the generated
KIR, comments, nested template literals and CRLF, and rejects output exceeding
the source size limit before writing. Object and assembly artifacts link and
run at O0 and O2 with output matching handwritten C++. The freestanding
cases produce host object and assembly artifacts.
[Workflow report](workflow-commands.json).

The source annotation example carries three obligations into KIR. It uses
`@kenbi` on a named function and on a block, and `@borrows(job)` on a task
parameter. The generated C++ declares `@borrows(p0)`. The matrix rejects a
missing checker and an unsupported scalar borrow, and compares the checked
async result with a handwritten C++ program using `std::async`. The
implementation reports 35 function entries, including eight modeled and
verified memory functions. ASan/UBSan and full Valgrind pass. Valgrind reports
six allocations, six frees, zero blocks at exit and zero errors.
[Source annotation example](../../examples/compiler-commands/annotations.kirsrc).

The frontend passed ownership, bounds and initialization checks for all 218
translation units and 696 reported function-name entries, with no findings or
vouches. The build checked the full frontend before compilation and rechecked
the updated parser and lowering units before recompiling them. The complete
frontend gate ran again for the focused language regressions. The retained
development bundle and its input manifest are in `build/pomec-workflow/`.

## Handwritten C++ baseline

The independent C++ reference computes the fixed-array reduction, module and
value-class example, owning string-array snapshots, and library results. The
CLI runtime checks also compare input, output and exit status, including normal
status 7. The reference itself passes Kenbi before compilation, with five
reported function entries and one modeled and verified memory function.
[Reference source](../../examples/native-build/reference.cpp).

| Public matrix | Native executions | Full Valgrind | ASan/UBSan |
| --- | ---: | ---: | ---: |
| [Release and relocated bundle](workflow-bootstrap.json) | 18 | 6 | 6 |
| [Native build and run](workflow-native-build.json) | 26 | 6 | 6 |
| [Project settings](workflow-project.json) | 27 | 6 | 6 |
| [Check, emission and library client](workflow-check-emit.json) | 1 | 0 | 0 |
| [Workflow, artifacts and source annotations](workflow-commands.json) | 10 | 1 | 1 |
| Total | 82 | 19 | 19 |

The count excludes executions of the reference itself. Every full-Valgrind
case reports zero errors and zero blocks at exit. All ASan/UBSan cases pass.
The schema-3 release smoke report records the reference source, checker scope
and expected C++ stdout. The local source-candidate command accepts that
report and its matching bundle manifest.

Two language-test families also use handwritten C++ for their expected
results. The class operator tests compare all 22 values and flags on 512
input pairs and a separate 1,024-pair sequence. Floating-point arithmetic
compares 12 observations for 996 bit-pattern inputs, using exact bits except
for NaN classification. Each family passed five executed modes, including
Clang O0/O2, GCC, ASan/UBSan and Valgrind. LSan's positive control was
unavailable under ptrace, so its skipped runs add no leak evidence.

This increment migrates the public CLI verification and the named language
tests. Existing language suites still include Go reference models. New C++
comparisons should preserve the existing inputs, observations and optimization
variants as those suites are migrated. Agreement establishes behavior for the
tested inputs and modes. In particular, checked operations, integer overflow
rules and ownership contracts require a reference that explicitly models
Pomeranian semantics where C++ leaves behavior undefined or unspecified.

## Reproduction

```sh
python3 scripts/verify-workflow-commands.py --driver build/pomec-workflow/pomec \
  --kenbi "<path-to-kenbi>" --report build/workflow-commands.json
```

See the [workflow guide](../workflow-commands.md) for commands, the
[source annotation guide](../source-koichiro-annotations.md) for the supported
syntax, and the [source candidate guide](../source-distribution.md) for the
release smoke invocation.
