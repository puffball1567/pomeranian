# Value-class compound property updates

A later [static setter increment](class-static-setters.md) adds class-qualified
writes; static-setter exclusions below describe this report's original scope.

Run date: 2026-11-16. [Language contract](../cpp-class-setters.md).

Nested writable storage was subsequently added in the
[nested-setter follow-up](nested-setters.md). Restrictions below describe the
implementation captured by this report's source fingerprints.

Readable instance setter properties now accept ten integer compound operators,
floating/complex four-operation compound arithmetic, owning string concatenation
and numeric prefix/postfix increment/decrement statements. A reached update
reads its getter once, evaluates the right operand once and invokes the setter
once. The existing fixed-width arithmetic and class-value replacement rules
remain authoritative. No KIR schema or production backend change is required.

The implementation extends `frontend/cpp/class_setters.cpp`, reusing ordinary
field-update type checks. Already checked operands are preserved across the
constructed getter/binary/setter expression. This retains contextual increment
units, differently sized integer shift counts, normal argument checking and
source evaluation order without introducing a second property read.

## Permanent workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendSetterUpdates` | 1,562 seeds × eleven profiles, 171 observed values per seed; canonical KIR roundtrip and handwritten-Go comparison |
| `TestCPPFrontendSetterUpdateShapes` | Nine executable graphs: loop actions, signed minimum division/remainder, parameter copies, setter chaining, three native-effect traces and both complex widths |
| `TestCPPFrontendSetterUpdateRejections` | Seventeen frontend-invalid programs with normal error exits |
| `TestCPPFrontendSetterUpdateCompilerMemory` | Twenty-seven compiler graphs: ten valid and seventeen normally rejected inputs |
| `TestCPPFrontendSetterUpdateAllocations` | 1,024 evaluations × eighteen scalar values = 18,432 observations; Go checksum and zero evaluation allocation/release assertions |

The matrix comprises eight fixed-width integer profiles with eighteen values
each, two floating profiles with eleven values each and one owning-string
profile with five complete values. It checks **267,102 observations per working
configuration**. Inputs include twelve explicit IEEE patterns plus the existing
1,550 boundary/consecutive/deterministic-random seeds. Counts are executed
observations, not unique-input or exhaustive-enumeration claims.

The Go oracle directly uses typed arithmetic and compound assignment. Its
integer operations wrap at each declared width, including through multiplication
and left shifts. Right shifts include uint64-wide counts; division uses a
nonzero typed divisor. Separate executable coverage checks signed minimum
division and remainder by minus one without executing an invalid operation.
Floating arithmetic uses explicit float32/float64 values; non-NaN results are
compared bit for bit, including signed zeros. NaN results compare by
classification because arithmetic payloads are not a language guarantee. The
earlier setter transport matrix retains its separate exact-bit copy coverage.

Snapshots include an old class copy and a bound method captured before any
write. Integer/floating setters count every reached replacement. Strings include
embedded NUL, invalid UTF-8 bytes and a multibyte scalar; complete old, copied and
concatenated values are compared, not only lengths or hashes. No generated C++
evaluator is reused by the Go oracle.

Native effect probes require `123` for getter/RHS/setter, `13` for an increment,
and `1` when a logical update skips both RHS and setter. A reached logical
assignment requires `123`. Complex64/complex128 compositions use exactly
representable components and preserve the old value-class copy.

Negative cases cover const bindings, mismatched operands, negative literal
shift counts, floating shift counts, unreadable setter-only properties,
unsupported boolean/string/aggregate/complex increments or arithmetic,
readonly method receivers, nested targets and updates used as expression
values. Invalid source is analyzed and rejected; it is never run.

## Memory and checker policy

Kenbi runs on the complete frontend before C++ compilation, with affirmative
file-wide ownership, bounds and initialization scope. Static double-free,
unvalidated-index and uninitialized-read controls must be detected without
executing those invalid programs. Generated workloads have separate gates.
No finding suppression, unsafe vouch or reduction in mandatory axes is used.

Generated comparisons run under Clang O0/O2 UBSan, GCC O2 UBSan, Clang
ASan/UBSan and full Valgrind. Instrumented compilers are built independently;
compiler-memory checks require byte-identical KIR or normal error diagnostics.
Sanitizer binaries are non-PIE and debug information is DWARF4.

The scalar allocation probe stages volatile inputs and computes a Go-derived
unsigned checksum over all 18,432 observations. Each evaluation must perform
no allocation or release under ordinary/sanitizer configurations. The Valgrind
variant retains the workload and checksum while omitting custom counter
assertions because Valgrind interposes allocation functions. The claim applies
to the executed scalar body; owning strings keep their normal allocation costs.

## Executed results

The **1,562-seed / 267,102-observation** matrix passed Clang O0/O2 UBSan,
GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (**25.28s**). The scalar
allocation probe passed all five working configurations (**15.05s**), with
Go checksum **7350045876062473337** and no evaluation allocation or release.

All **nine corrected executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan
and full Valgrind (**37.18s**). All **seventeen invalid programs** were rejected
normally (**0.13s**). The **27 compiler graphs** passed independent ASan/UBSan
(**316.12s**, including the instrumented build) and full Valgrind (**53.39s**),
preserving byte-identical KIR or normal error diagnostics. The compiler-memory
group passed in **370.21s**.

The final three-group composition/rejection/compiler-memory run passed in
**554.679s**, including a fresh whole-frontend Kenbi gate and verified ordinary
snapshot reuse. The matrix/allocation results come from the preceding focused
run; their inputs were unchanged by the composition-fixture correction. Each
of the five new groups has a passing result. These are targeted checks rather
than a complete repository regression run.

Kenbi checked **197 frontend translation units / 625 reported function-name
entries** on all three mandatory axes, with zero findings and zero unsafe
vouches. Legacy `memoryFunctions` / `verified` counts are zero; affirmative
file-wide scope and static controls establish active checking.

All eight selected existing class/getter/setter regression groups passed.
These include the earlier 1,550-input setter comparison, thirteen executable
setter compositions, twenty-seven normal rejections, and **42 compiler graphs**
under independent ASan/UBSan (**388.51s**, including the build) and full
Valgrind (**103.37s**). Existing class/getter Go comparisons check 203 inputs
each at Clang O0/O2 UBSan; all 24 existing getter rejections remain rejected.

The CLI example prints `42` and exits zero under Clang O2 ASan/UBSan, UBSan
alone and ordinary non-PIE compilation. Its separate Kenbi gate covers **24
function-name entries** with file-wide ownership, bounds and initialization,
zero findings and zero unsafe vouches. Full Valgrind reports **zero errors,
2 allocations / 2 frees and zero bytes / blocks remaining at exit**.

LSan positive controls report the environment's ptrace incompatibility. Skips
provide **no leak-free evidence**. ASan uses `detect_leaks=0`, and full Valgrind
supplies the working independent leak checks.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed;
production `go vet` passed for these packages and KIR. The three generated
progress documents were refreshed. Durations include compilation where
applicable and are not runtime benchmarks.

Development validation identified two fixture issues: overlapping class and
function names, and an unsupported direct floating-to-integer cast in a complex
composition. Corrected fixtures use distinct names and direct component
comparisons. The relevant groups were rerun. Earlier combined invocations had
an overall failure status and are not counted as all-pass repository runs.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(SetterUpdate|ClassSetter|ClassGetters(Differential|Rejections)$|ClassesDifferential$)' \
  -count=1 -timeout=40m
```

The [CLI example](../../examples/setter-updates.kirsrc) computes `42` from a
copied counter and two property updates. This feature retains the direct
mutable-binding restriction: nested setter targets and expression-valued
updates remain rejected. Static setters, reference-identity classes and source
inheritance are separate work. Existing logical assignment remains conditional
and uses its dedicated control-flow lowering.

The original source plan remains **2 complete / 46 partial / 0 pending** of 48
(**4.2% complete**, **100% first-use reach**). The selected native correspondence
inventory remains **6 complete / 22 partial / 9 pending** of 37; all eighteen
managed API goals remain partial. This extends existing partial goals rather
than changing their acceptance criteria or denominators. These figures are not
whole-language completion or exhaustive C++ syntax coverage.

## Source provenance

Kenbi was rebuilt from captured working-tree sources based on HEAD
`348886e40bad226bf2546c652a4afe562056473c`, including 0.1.2 package metadata.
Its 22-file canonical source manifest SHA-256 is
`da54fcfc707bcd6865cba5db07bd9dd1fe4273c88b59d9fce0ee758607ad14c4`.
The eight-file checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifests map relative filenames to file SHA-256 values in UTF-8
JSON with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Flat frontend `.cpp` / `.hpp` | 357 | `d2d50908d45f0a2583180e5295c93507dac1f65798ce8e77a0f5b89061ee1c76` |
| Flat production KIR `.go`, excluding tests | 277 | `44ab4a78031f6c4e02fc94f062ba42d81edc6e9948f55abd8cfe2ed0f8cd6573` |

The ordinary frontend snapshot matches the current source inventory. Its binary
SHA-256 is `865169386f02fbac016199aaa5d64ae40dc06f62b1425e66c14924a64392379e`.
Snapshot checks establish source/compiler/flags/binary integrity, not artifact
authenticity. The instrumented compiler is built independently. Toolchain:
Clang 14.0.0, GCC 11.4.0, Go 1.26.10 and Valgrind 3.18.1 on Linux amd64.

## Temporary-file cleanup

After all checker, compiler and test sessions finished, the exact task-owned
temporary root was removed, including checker/dependency copies, Nim/Go
caches, frontend snapshots, instrumented compilers, generated programs and
raw logs. Removed allocated storage: **342.1 MiB** (unique inodes).
Permanent implementation, tests, examples and reports remain in the project.
Unrelated temporary files were left untouched.
