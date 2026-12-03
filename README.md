# Pomeranian

Pomeranian is an experimental, statically typed language for writing native
C++ programs with TS-like syntax. It combines automatic memory management
with Kenbi checks built into the compiler workflow. You can use C++ libraries
through explicit contracts for ownership, borrowing and effects.

`pomec build` checks the generated C++ with Kenbi before native compilation.
A Red result stops the build. The default gate checks ownership, bounds and
initialization so problems such as supported use-after-release and out-of-bounds
accesses can be caught before execution. The compiler invokes a separately
installed Kenbi release.

The compiler command is **`pomec`**.
Use `pomec help` for commands and `pomec help <command>` for their options.
See the [project workflow](docs/workflow-commands.md) for project setup, tests,
formatting, C++ bindings, dependencies and native artifacts.

```ts
function sum(values: [4]int64): int64 {
  let total: int64 = 0;
  for (const value of values) {
    total += value;
  }
  return total;
}

function result(): int64 {
  return sum([3, 7, 11, 21]);
}
```

The executable example prints `42`. Source passes through an independent C++
frontend, KIR validation and C++20 generation, then a native compiler:

```text
Pomeranian source -> C++ frontend -> KIR -> C++20 -> native executable
```

The frontend is implemented in C++; the KIR validator and emitter currently
use Go. KIR is the intermediate representation, not the language name.

## Try the development version

Start with [getting started](docs/getting-started.md). The source build needs
Go, a C++20 Clang toolchain and an explicitly selected **Kenbi release build**.
The initial documented environment is Linux x86_64 with libstdc++.

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags='-X=go-to-nim/internal/buildinfo.Version=0.1.0' \
  ./tools/pomeranian-bootstrap \
  -kenbi "<path-to-kenbi>" -out build/pomeranian
build/pomeranian/pomec -version
build/pomeranian/pomec build -kenbi "<path-to-kenbi>" \
  -o build/main examples/quickstart/main.kirsrc
./build/main
```

For a temporary checked build followed by execution:

```sh
build/pomeranian/pomec run -kenbi "<path-to-kenbi>" examples/quickstart/main.kirsrc
```

`run` forwards standard streams and program arguments, preserves the program's
exit status and removes its temporary binary. See
[running programs](docs/running-programs.md) for execution deadlines and `--`
argument separation.

Build settings can be shared through an explicitly selected
[project file](docs/project-files.md):

```sh
build/pomeranian/pomec run -project examples/projects/quickstart/pomec.json \
  -kenbi "<path-to-kenbi>"
```

The [compiler command guide](docs/compiler-commands.md) also covers `check`
without linking/execution and `emit` for atomic C++/KIR/header output.

The builder checks all frontend translation units with Kenbi before native
compilation and produces both public CLIs plus their matching frontend.
The driver finds that sibling frontend automatically. A successful
`pomec build` links the hosted executable and replaces the requested output
atomically. The source-generation interface also supports custom native
workflows. See the
[native build guide](docs/native-build.md) for options and initial host limits.

The first experimental source release is **0.1.0**. See the
[v0.1 release scope](docs/release-v0.1.md) for supported platforms and language features.

## Usable scope

- Typed functions, defaults, recursion, branches, loops and switches.
- Scalar values, strings, records, classes, fixed/dynamic arrays and maps.
- Checked concrete generics, callbacks and multiple source files.
- Automatic owning values, inferred borrows and supported shared/weak storage.
- Explicit C++ imports, selected native classes/templates, native values,
  copied reference results and selected C ABI exports.

Each family retains limits on types, signatures and composition. General C++
inheritance, raw pointers/references, unions, atomics, MMIO and unrestricted
header/template discovery are not implemented. This is not TypeScript, npm or
whole-C++ compatibility. Current source examples use the provisional `.kirsrc`
extension, which may change before a stable release.

The [source capability checklist](docs/cpp-source-progress.md) and
[C++/Pomeranian correspondence](docs/cpp-pomeranian-correspondence.md) record
accepted scopes and test evidence. Their counts are selected work inventories,
not overall completion percentages or standard-library coverage.

## C++ libraries and memory

`pomeranian-bindings` discovers explicitly selected declarations with Clang.
It generates an import catalog; arbitrary headers do not automatically become
safe source APIs. Reviewed lifetime/ownership/effect contracts remain necessary.
See the [native string-array example](docs/cpp-native-string-arrays.md) and
[header discovery](docs/cpp-header-discovery.md).

Ordinary source code uses automatic cleanup. The compiler validates supported
ownership and borrowing rules, and generates C++ values, moves and RAII.
Read the [memory policy](docs/memory-management.md) and
[Kenbi integration boundaries](docs/kenbi-configured-safety.md) for the precise
scope. Verification includes handwritten C++ comparisons, ASan, UBSan, LSan
and Valgrind. See the [verification index](docs/kenbi-compiler-verification.md).

## License

Pomeranian is available under [Apache-2.0](LICENSE). The
[generated-output permission](docs/generated-output-permission.md) covers
Pomeranian code automatically included in your generated sources, headers,
libraries and executables. You may distribute those artifacts under terms of
your choice.

## Development

[Contributing](CONTRIBUTING.md) describes the package structure and grouped
checks. The [source-candidate guide](docs/source-distribution.md) describes
local, checksummed archives tied to a matching build and completed smoke matrix.

The [retained development notes](docs/legacy-development.md) describe earlier
Go-to-Nim and Kinmokusei bridge assets. Those paths remain available for
engineering work and are not Pomeranian output commitments. Existing Go module
paths and KIR serialization identities stay unchanged. Previous `pomeranian`,
`hakuryu`, `hakuryu-bindings` and `kir-source` commands remain compatibility
entrypoints.
