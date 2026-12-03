# Getting started with Pomeranian

Pomeranian 0.1.1 is an experimental source release. The
[release scope](release-v0.1.md) lists the supported platform and features.

## Requirements

The documented verification environment is **Linux x86_64**, Go **1.26.10**,
Clang **14.0.0** with C++20/libstdc++, and a current **Kenbi release build**.
Other host/toolchain combinations are not part of this first verified release
profile. Nim is needed only when building Kenbi separately, not to generate or
compile Pomeranian programs.

Obtain and build Kenbi according to its
[project instructions](https://github.com/puffball1567/kenbi/tree/1ab2e9dbf2a5da025f1409b5bdfb2f817123a1a3).
Use a release
build and select its executable explicitly; the bootstrap does not download or
silently substitute a checker. The current verified checker is Kenbi
`0.3.0` at `1ab2e9dbf2a5da025f1409b5bdfb2f817123a1a3`.
The [checker verification record](verification/v0.1.0-candidate.md#checker-and-reproduction)
records the binary identity and required checks. See the
[Kenbi update procedure](../CONTRIBUTING.md#kenbi-updates) when selecting a
newer revision.

## Build the compiler bundle

From the repository root:

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags='-X=go-to-nim/internal/buildinfo.Version=0.1.1' \
  ./tools/pomeranian-bootstrap \
  -kenbi "<path-to-kenbi>" -out build/pomeranian
```

`KIR_KENBI` can supply the checker instead of `-kenbi`. The build verifies static
positive controls, checks every frontend translation unit with file-wide
ownership/bounds/initialization, compiles the frontend, then builds both CLIs.
No failed check is skipped. Native frontend compilation can take several
minutes. Go toolchain downloads are disabled for the child Go builds.

The output directory must be new; an existing bundle is not overwritten.
Choose another `-out` path for another build. Failed builds clean their staging
and scratch files and publish no incomplete bundle. No generated native code
is compiled by the positive controls.

The bundle contains:

- `pomec`: source-to-KIR/C++ driver.
- `pomeranian-bindings`: selected Clang declaration discovery.
- `pomeranian-frontend`: the matching independent C++ frontend.
- `build-manifest.json`: version, relative source hashes, tool/artifact hashes,
  frontend flags and checker summary.

The manifest detects changed inputs and identifies artifacts. It is not a
signature, a hermetic-build claim or a proof about arbitrary external libraries.
The builder rejects source/tool changes detected during the build. Distribute
or move the three executables together; the driver locates its frontend beside
its own executable, including when the driver is accessed through a symlink.
An explicit `-frontend <path>` remains available for development.

```sh
build/pomeranian/pomec -version
build/pomeranian/pomeranian-bindings -version
```

Expected version lines are `pomec 0.1.1` and
`pomeranian-bindings 0.1.1`. The development build reports `0.1.0-dev` when
the linker override is omitted. Version queries do not require a frontend,
source file, binding plan or Clang execution.

## Generate and run a program

The compiler command is `pomec`; Pomeranian remains the language name.
`pomeranian-bindings` and `pomeranian-frontend` retain their existing helper names.
New bootstrap bundles contain `pomec`. The `tools/pomeranian` package remains a
compatibility entrypoint with the same options and compilation behavior.
The [command verification record](verification/pomec-command.md) includes the
new bundle identity and native smoke results.

[The first example](../examples/quickstart/main.pome) sums a fixed array.
Use the same checked Kenbi executable selected for the compiler build:

```sh
build/pomeranian/pomec build -kenbi "<path-to-kenbi>" \
  -o build/main examples/quickstart/main.pome
./build/main
```

The build command generates C++, checks the static controls and generated unit
with Kenbi, then invokes Clang/C++20 at O2. The example prints `42`. Failed
verification or compilation preserves a previous executable and cleans staging.
The command does not execute the program. See [native build](native-build.md)
for search/link options, deadlines and the initial Linux x86_64 host profile.

To build and execute with automatic temporary-file cleanup:

```sh
build/pomeranian/pomec run -kenbi "<path-to-kenbi>" examples/quickstart/main.pome
```

This also prints `42`. The same mandatory generated-code checks run before
execution. [Running programs](running-programs.md) covers arguments, streams,
exit status and the optional execution deadline.

For C++ source output and a manually controlled native pipeline:

```sh
build/pomeranian/pomec emit -kenbi "<path-to-kenbi>" -executable \
  -o build/main.cpp examples/quickstart/main.pome
```

The public driver emits file-wide Kenbi opt-in comments for ownership, bounds
and initialization in C++ implementation output. They configure analysis;
they are not a verification result. Run Kenbi before native compilation and
stop if it reports an error. In a shell, the conditional chain below enforces
that order:

```sh
"<path-to-kenbi>" --format=json build/main.cpp -- -std=c++20 &&
  clang++ -std=c++20 -O2 build/main.cpp -o build/main &&
  ./build/main
```

The checker prints JSON, followed by the program's output `42` on success.
No generated program is executed after a checker or compiler failure.
The [second example](../examples/quickstart/modules.kirsrc) combines a relative
function import and a local value class; substitute its source filename to run
it through the same steps. It also prints `42`.

For validated KIR JSON instead of C++:

```sh
build/pomeranian/pomec emit -kenbi "<path-to-kenbi>" -emit kir \
  -o build/main.kir.json examples/quickstart/main.pome
```

Without `-executable`, C++ output has no generated `main`. Library mode and
selected C ABI exports are documented in [the source driver](cpp-source-driver.md).
New projects use `.pome`. Relative imports can refer to either `.pome` or
existing `.kirsrc` files using their full filenames.

## C++ libraries

The [owning string-array example](cpp-native-string-arrays.md) contains native
headers, explicit selections and source code. `pomeranian-bindings` emits the
catalog consumed by `pomec -cpp-bindings`. Native include and link flags
must also be supplied to the final compiler. Discovery parses declarations; it
does not prove a library's lifetime promises or automatically bind every header.
Use the explicit [verified import profile](cpp-verified-imports.md) where it
applies. Full arbitrary C++ discovery and general source pointer/manual blocks
remain outside v0.1's implemented scope.

## Diagnostics and help

`pomec help` lists the command interface; `pomec help check` and
`pomec help emit` describe verification and source-output options. Use
[`check` and `emit`](compiler-commands.md) to validate an entry or produce
artifacts without building/running an executable. `pomec version` is an alias
for the existing standalone `-version` query.

`pomec -h` and `pomeranian-bindings -h` describe current options. Errors go
to standard error and return a nonzero exit status. Generation returns no source
artifact on failure; shell redirection can still create an empty destination
file. Treat a failed generation command as a failure rather than compiling that
file. The driver never silently chooses a frontend from `PATH`.

Development and memory checks are described in [contributing](../CONTRIBUTING.md)
and the [verification index](kenbi-compiler-verification.md).
