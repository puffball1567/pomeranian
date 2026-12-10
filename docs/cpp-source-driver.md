# Pomeranian source generation command

`tools/pomec` connects an existing independent C++ frontend executable to
the retained Go KIR validator/emitter. It is not the Kinmokusei frontend bridge
and does not mean that the entire compiler has been ported to C++.

Pomeranian is the source-language name; `pomec` is its user-facing command. KIR
names the intermediate representation. `tools/pomeranian`, `tools/hakuryu` and
`tools/kir-source` remain compatibility entries using the same driver
implementation, and the checked C++ frontend's
internal executable name remains `kir-source`. The default interface generates
source artifacts. The canonical command also provides
[`pomec build`](native-build.md) for checked hosted compilation and linking;
compatibility entrypoints retain the source-generation interface.

The [source-distribution bootstrap](getting-started.md#build-the-compiler-bundle)
builds both public CLIs and a matching `pomeranian-frontend`. The driver selects
that sibling automatically when `-frontend` is omitted; an explicit selection
still takes precedence, and an unrelated frontend on `PATH` is not substituted.
`-version` prints the distribution version without processing source or needing
a frontend. The driver runs Koichiro on the generated C++ implementation before
returning any artifact. Select the checker with `-koichiro` or set
`KIR_KOICHIRO=<path-to-koichiro>` before using the commands below. C++ implementations
retain the file-wide ownership, bounds and initialization annotations used
for the check. KIR JSON and public headers retain their own formats.

Build the driver with `go build -buildvcs=false -o build/bin/pomec ./tools/pomec`.
Its help is available through `build/bin/pomec -h`. The examples below use `go run`
so they do not require an installed driver. Existing `.kirsrc` fixtures remain
valid; this naming update does not choose a public source-file extension.

Run Koichiro with the intended C++ implementation files and flags before building
the frontend, as described in [compiler verification](koichiro-compiler-verification.md).
The source-generation interface never builds that frontend, runs generated code,
or silently invokes another frontend. The separate `build` and `run` commands
orchestrate checked native compilation/execution. Supplying a frontend binary
is not proof that it has been checked;
the caller is responsible for the check/build provenance.

## Executable and KIR output

The explicit [`emit` command](compiler-commands.md#source-and-header-emission)
shares these source profiles, supports project settings and can atomically
write an artifact with `-o`. The legacy flag interface below remains available.

The default output is C++ without a generated `main`. Use `-executable` to
emit the hosted driver. The driver prints the value returned by a
zero-argument `result()` function. If the entry file defines no `result`
function, the driver invokes `main(): void` and exits with status 0 on
normal return.

```sh
go run -buildvcs=false ./tools/pomec \
  -frontend "<path-to-checked-frontend>" -executable program.kirsrc
```

Use `-emit kir` for validated, normalized KIR. Required Koichiro imports retain
their verification obligation in JSON, not a reusable proof; see
[verified imports](cpp-verified-imports.md) for `// @koichiro` and `-koichiro`.
With no source filename, or with `-`, the driver reads standard input. Exactly
one entry source file is accepted. With a filename the C++ frontend resolves
[named source imports](cpp-source-overview.md#source-modules), including typed
constants, relative to that file. `-module-root` selects the allowed root;
stdin-only input cannot resolve source-module imports.

`-pointer-bits 32` or `-pointer-bits 64` enables explicit pointer-width integer
types and preserves a checked C++ target contract. This does not select a compiler
target or sysroot; see [pointer-width profiles](cpp-target-width.md).
`-data-model ilp32|lp64|llp64` additionally enables C++ integer-width aliases and
checks native `int`/`long` widths; it implies the corresponding pointer width.
For source emission, `-target` and `-sysroot` apply to the verification Clang
invocation. Supply `-I` directories for native headers outside the selected
binding catalog's directory. Select a target with a compatible data model.

Use `-freestanding` for the [freestanding source profile](cpp-freestanding-source.md).
Add `-freestanding-max-array-elements N` to admit fixed scalar arrays with a
per-value flattened element-slot cap. Add `-freestanding-max-record-fields N`
for records with a per-value scalar-leaf cap. Both caps are required for mixed
array/record values. The driver checks
every function against the restricted nonallocating subset.
`-freestanding-max-call-depth N` additionally rejects recursion and direct
source call chains deeper than `N`, including in unused functions. It is not
a native stack-byte or execution-time bound.
The target build must separately audit its generated object and dependencies.

## Native C++ library artifacts

The example exports fixed-width scalar APIs. Generate its implementation and
public header separately:

```sh
mkdir -p build
go run -buildvcs=false ./tools/pomec \
  -frontend "<path-to-checked-frontend>" -library sample \
  examples/source-library.kirsrc > build/sample.cpp
go run -buildvcs=false ./tools/pomec \
  -frontend "<path-to-checked-frontend>" -library sample -header \
  examples/source-library.kirsrc > build/sample.hpp
```

A C++ consumer includes `sample.hpp` and calls `sample::add(39, 2)` or
`sample::positive(1)`. Compile the consumer and generated implementation with a
compatible C++20 toolchain. The source driver's target options apply to
Koichiro's analysis. Use a native build command when compiling or linking artifacts.

`-library` enables the frontend's explicit export mode; no `result` entry is
required. `-header` requires C++ library output. `-executable` cannot be combined
with library mode or KIR output. `-library sample -emit kir` emits library KIR and
also validates the requested public namespace. Public signatures currently allow
fixed-width integers/booleans, owning strings, concrete callbacks, structural
records and fixed arrays of public values, plus void results, but not general-resource
interfaces. See [native array APIs](cpp-library-arrays.md),
[owning string APIs](cpp-library-strings.md) and
[native callback APIs](cpp-library-callbacks.md) and
[native record APIs](cpp-library-records.md).
Ordinary exports use native C++ linkage. Select `export c` in source
to additionally publish a global C ABI; `-library sample -cabi-header` emits only
those declarations in a C-compatible header. It cannot be combined with `-header`
or `-emit kir`. See [selected C ABI exports](cpp-source-cabi.md).

## Failure and resource boundaries

Input is limited to 1 MiB, frontend KIR output to 64 MiB, and frontend diagnostics
to 1 MiB. `-timeout` sets the generation and verification deadline (30 seconds by
default) and must be positive. The command buffers and verifies before writing
its result, so frontend, validation or Koichiro failures produce no artifact bytes
on stdout. Errors
go to stderr with a nonzero exit. Shell redirection can still truncate an existing
destination before the command starts; use new destinations when preserving
existing artifacts matters. Two library-output invocations should use identical
source and frontend versions.

Tests exercise file/stdin input, both KIR modes, executable C++ generation,
separate library consumer linking, rejection without partial stdout, option
validation and size limits. The freestanding profile has separate source and
native-object integration tests.
