# UTF-8 scalar search verification

Run date 2026-11-11.

`indexOfUtf8` and `lastIndexOfUtf8` return the first and last zero-based
Unicode scalar positions of an exact match. Both operands must contain valid
UTF-8. A valid miss returns `{ok:true,value:-1}`, while malformed input returns
`{ok:false,value:0}`. An empty needle selects the initial or final scalar
boundary, depending on the search direction. [API reference](../cpp-text-utf8.md)

The helper validates the needle and searches for its bytes using
`std::string::find` or `rfind`. It scans the entire text to validate UTF-8 and
convert the byte offset to a scalar position without allocating a decoded
array. A nonempty valid UTF-8 needle starts on a scalar boundary in valid
text. Operand staging preserves left-to-right evaluation and copies the text
when evaluating the needle can affect its storage.

The handwritten Go model uses `utf8.ValidString`, `strings.Index`,
`strings.LastIndex` and `utf8.RuneCountInString`. It compares each status flag
and signed index for both directions through direct methods and typed
`std/text` wrappers. The inputs include all two-byte strings paired with
three needles, overlapping ASCII and multibyte matches, NUL, malformed text
and needles, and strings with 65,536 scalar values. A separate trace checks
operand evaluation for both directions and a discarded result. The CLI
example combines the search results with scalar slicing.
[Example](../../examples/text-utf8-search.kirsrc)

KIR tests check the operand and result contracts, canonical transport and
staging. The compiler memory workload compares both valid module output
and normal rejection diagnostics with the ordinary frontend.

Run the focused native suite with a source-current Kenbi executable.

```sh
KIR_KENBI=/path/to/kenbi \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendTextUTF8(Search.*|Access|AccessRejections|Transport)$' -count=1 -v -timeout=25m
```

## Generated programs

Both source surfaces matched Go on all **201,067 search rows**. Clang O0 and
O2 with UBSan, GCC with UBSan, ASan with UBSan and full Valgrind passed. The
evaluation trace matched **121212** with search results **1** and **3** in
all five modes. The CLI example returned **42** under both Clang UBSan builds,
ASan/UBSan and full Valgrind. The previous scalar-access comparison passed
**140,373 rows**. Valgrind treats all leak kinds as errors.

## Compiler and static checks

The focused frontend suite passed in **562.858s**. Kenbi's ownership,
bounds and initialization positive controls passed before compilation.
Kenbi reported file-wide coverage on the three axes for **171 translation
units** and **558 function-name entries**, with zero findings and zero
unsafe vouches.

ASan/UBSan and full Valgrind each passed **14 compiler graphs**. Two valid
graphs reproduced the ordinary frontend's KIR. Twelve invalid graphs
reproduced the diagnostics and exited with status 1. The ASan/UBSan group
took 204.77s including the instrumented build. The Valgrind group took
17.41s. Three LSan groups were skipped after the independent runtime
control reported ptrace incompatibility.

The focused KIR text and byte-order tests, coverage reporting, source
compiler and source CLI tests passed. Scoped Go vet passed for those
packages. The full KIR regression remains unverified. Five validation
tests reproduced the same failures with the new search operations
disabled, covering borrow profiles, mutable borrows, map storage and
shared controls.

## Inventory and toolchain

The source plan contains 48 usable items, including two complete and 46
partial. The C++ low-level inventory contains six complete, 22 partial
and nine pending items. The managed inventory has 18 partial families.
The `std/text` inventory contains 30 exports, and the string method table
contains 39 spellings. [Source plan](../cpp-source-progress.md) · [C++ correspondence](../cpp-hakuryu-correspondence.md)

The Linux amd64 run used Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and
Go 1.26.10. Kenbi was built from 21 CLI source files at revision
`c279cdab9655a1dff90b8cf203672fbb55fdb204`. The checker sources matched
the current checkout. The ordinary frontend snapshot matched all 305 C++
source and header files and the Clang executable hash.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `4c53ebd89518d34b2c6f060caca45dc8c39709a728b8e83e07f5da235b709b61` |
| Frontend source inventory | `a029b370988a04c51e9ceade4ed9c40452f88917dd29c373dc4f3c8443f93c43` |
| Ordinary frontend executable | `84cf67c9c3cb5d6a50cfab6d755bc4e48b4ad3c8477363d37d57fa99856cb646` |
| UTF-8 search backend source inventory | `6c3713f5e77fac3be1f4c140e3700cf93cb745e264149daeb6c25efba7ae576b` |

## Temporary files

The run removed 3,703 task-owned files totaling 289,827,102 bytes, including
the checker build, frontend snapshot, Go cache and logs. The test harness
cleaned its generated programs and per-test directories.
