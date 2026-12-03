# Mandatory Kenbi Red gate

Date: 2026-11-22. Version: **0.1.0-dev**. The Linux x86_64 matrix uses Kenbi
release revision `976432d3064360050e8a3bfca5d5b001327be9aa` and Clang C++20.

The driver runs Kenbi after generating the C++ translation unit. The gate
requires zero Red functions and findings, zero unsafe vouches, successful
checker execution and affirmative file-wide ownership, bounds and
initialization checks. The static positive controls must demonstrate that
the checker can detect errors. Source-only commands verify an implementation
before returning C++, KIR or either public header format.

## Rejection evidence

The [command verifier](../../scripts/verify-compiler-commands.py) first runs
the real checker. A test proxy changes only its successful generated-unit
report's Red count to 1, preserving the empty findings list and exit status
0. The driver rejects the result on **10 paths** covering legacy emission,
C++ stdout, KIR file output, C++ and C ABI headers, assembly, build, check,
run and test. These failures emit no stdout, preserve the previous file,
and clean their staging. The build ordering test also asserts that the
compiler never runs after a Red result or a missing Red count.

Both CLI source interfaces reject an unannotated program without a selected
checker. The real checker accepts an explicit x86_64 Linux target and matching
LP64 data model and rejects an LLP64 contract for that same target.
The controls are static analysis inputs.
[Command results](kenbi-red-commands.json).

## Native regression evidence

The native [build/run](kenbi-red-native-build.json),
[project](kenbi-red-project.json), [workflow](kenbi-red-workflow.json) and
[bundle smoke](kenbi-red-bootstrap.json) matrices also pass with independent
handwritten C++ results. Including the C++ library client from the command
matrix, they exercise **82 successful native executions**, including **19
full-Valgrind checks** and **19 ASan/UBSan checks**. Each full-Valgrind run
reports zero errors and zero remaining blocks. The public matrix uses
Valgrind for leak evidence.

The development pair in `build/pomec-red-gate/` uses the same checked C++
frontend as the workflow build. Its 398 C++ frontend source/header inputs
and executable hash match the retained frontend manifest. The changed Go
driver is rebuilt from the current sources. Focused Go tests, coverage
report tests and vet pass.
The current checker reports `red=0` and all three file-wide axes across the
218 frontend translation units and 696 reported function-name entries.

The verified scalar-borrow fixture declares its pointer/count relationship
with `@counted_by(input: count)`. The generated calls pass the array size.
With this contract present, the adapter passes its borrow check and the
generated translation unit passes the mandatory bounds check.

All 84 selected existing CLI/driver tests pass after including native header
paths and declaring the pointer/count contracts on the two borrow fixtures.
The focused KIR borrow tests pass with the current checker. The source
candidate validator accepts the current bundle and updated smoke report.
