# Compiler commands

The canonical compiler command is `pomec`. See the
[project workflow](workflow-commands.md) for setup, testing, formatting,
dependencies, object files and assembly. Command help and version queries
work without the frontend, Kenbi or Clang on PATH:

```sh
pomec help
pomec help check
pomec help emit
pomec version
```

`-h`/`--help` show the command overview; `-version` retains its standalone
version-query behavior. The legacy source-generation flag interface remains
available. Use [getting started](getting-started.md) to build a matching driver
and frontend before source processing.

Every compiling command generates C++, then runs Kenbi before publishing
an artifact or invoking native compilation. Select Kenbi with `-kenbi`,
`KIR_KENBI`, or the project tool setting. The driver requires an affirmative
report for ownership, bounds and initialization with `coverage.red = 0`.
Findings, unsafe vouches, incomplete reports and failed checker runs stop the
command.

## Checking without an executable

```sh
pomec check -kenbi "<path-to-kenbi>" main.kirsrc
pomec check -project pomec.json -kenbi "<path-to-kenbi>"
pomec check -library sample -kenbi "<path-to-kenbi>" library.kirsrc
```

`check` processes the program entry/import graph or an exported library root.
It runs frontend syntax/type checking, KIR validation and C++ generation, then
the mandatory Kenbi positive controls and generated-unit checks. Only after
those pass does Clang run `-fsyntax-only`, with no object, executable, linking
or program execution. Temporary files are removed on success or failure.
Success diagnostics go to stderr; stdout is empty.

The current native checking profile is hosted Linux x86_64 with the host data
model. It shares build options for frontend, checker, compiler, optimization,
include paths, modules, binding catalog, scalar-owner capacity and deadline.
`-library <namespace>` selects the library source mode. `-o`, `-L` and `-l`
are not check flags. Configured link settings are not used to resolve libraries;
missing native symbols/library binaries can still fail at a later link step.
The configured persistent build output is left untouched.

`check` and `build` share one checked-generation path. Their Kenbi analysis
uses the same C++ standard, optimization selection and explicit include paths
as native compilation/syntax analysis, including optimization-dependent
preprocessor conditions. No verification-bypass option is provided.

## Source and header emission

```sh
export KIR_KENBI="<path-to-kenbi>"
pomec emit -executable -o build/main.cpp main.kirsrc
pomec emit -emit kir -o build/main.kir.json main.kirsrc
pomec emit -project pomec.json -executable -o build/main.cpp
```

`emit` shares the existing validated source-generation profiles. C++ is the
default format; add `-executable` for a generated `main`, otherwise C++ is a
source fragment. `-emit kir` writes validated KIR JSON. Without `-o`, or with
`-o -`, output goes to stdout. An explicit file output produces no stdout;
progress goes to stderr.

Library and C ABI headers use the same flags as the existing source driver:

```sh
pomec emit -library sample -o build/sample.cpp library.kirsrc
pomec emit -library sample -header -o build/sample.hpp library.kirsrc
pomec emit -library sample -cabi-header -o build/sample.h library.kirsrc
```

The source must select `export c` declarations for C ABI header emission.
Neither KIR JSON nor public headers receive C++ analysis opt-in comments.
C++ implementation output retains the three opt-ins used for its verification.
For subsequent native compilation, use the same target and include options or
run the appropriate native gate with the intended options.

`emit` verifies a generated implementation before returning C++, KIR or
headers, including source without annotations. It also fulfills
[source annotation](source-kenbi-annotations.md) and `@kenbi` import
obligations. Assembly invokes Clang after the native Kenbi gate.
Project entry, module/binding settings, checker, scalar-owner capacity and
deadline are shared. The persistent build output is ignored. Native linker and
optimization settings do not optimize emitted source. Explicit source flags
include the existing width/data-model contracts and freestanding profile.
For C++, KIR and header output, `-target` and `-sysroot` select Clang's analysis
target and sysroot. They must support the source's chosen data model. See
[source generation](cpp-source-driver.md) for those profile limits.

## Artifact replacement and input protection

File emission stages a regular nonexecutable file beside the output, closes it
and renames it into place only after successful generation. A failed generation,
write or handled cancellation preserves the previous artifact and removes its
temporary file. Prefix/body output is written in segments without duplicating
the complete generated source buffer.

Existing regular nonexecutable outputs can be replaced. Symlinks, directories,
executables, the entry source, selected project, import catalog and known native
headers resolved from the catalog/project include paths are protected, including
hard-linked aliases. `.kirsrc` and `.km` output names are rejected. These guards
protect known inputs; they do not describe a complete native include graph.

Shell redirection of stdout retains normal shell behavior and can create an
empty/partial destination when a command fails. Prefer `-o` when preserving an
existing generated file matters. Project/configuration directories are never
selected automatically.

## Verification

The [Red gate verification](verification/kenbi-red-gate.md) records command
behavior, artifact identities and native regression results.

```sh
python3 scripts/verify-compiler-commands.py --driver build/pomeranian/pomec \
  --bindings build/pomeranian/pomeranian-bindings \
  --kenbi "<path-to-kenbi>" --report build/compiler-commands.json
```

The matrix checks program/library checking, file/stdout/legacy equality for
C++ and KIR, Red rejection, known-input and previous-output protection,
tool-independent help and a C++ client using both native and C ABI headers.
The generated implementation and client are checked before native compilation.
The [project matrix](project-files.md#verification) additionally covers shared
build/run behavior with handwritten C++, ASan/UBSan and full Valgrind.
