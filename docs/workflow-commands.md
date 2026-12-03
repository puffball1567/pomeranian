# Project and compiler workflow

Use `pomec help <command>` for flags. Start with a checked compiler bundle
and select a Kenbi release executable. See [getting started](getting-started.md).

```sh
pomec doctor -kenbi "<path-to-kenbi>"
pomec init sample
pomec test -project sample/pomec.json -kenbi "<path-to-kenbi>"
```

`doctor` prints the paths and versions of the selected frontend, Kenbi and
C++ compiler. It also checks configured include and library directories. The
frontend version line identifies its driver protocol. Use `check` to validate
an actual program and `build` to validate linking.

`init [directory]` creates `pomec.json` and `main.kirsrc`. The sample prints
42 and its build output is `build/main`. The default directory is the current
directory. Each destination must be absent.

`test` accepts one or more explicit source entries. When given only a project,
it uses the configured entry. Each case is a Pomeranian program and a nonzero
exit status fails the case. Program output goes to stdout. Case status and
the summary go to stderr. Cases run in argument order and the CLI exits
nonzero if any fail. `-run-timeout` defaults to 30 seconds per case. Each build
uses the same Kenbi gate as `run` and cleans up its temporary executable.

```sh
pomec test -project pomec.json tests/first.kirsrc tests/second.kirsrc
pomec fmt --check src/main.kirsrc
pomec fmt -w src/main.kirsrc
pomec fmt src/main.kirsrc
```

`fmt` adjusts brace indentation and trailing whitespace in code. It preserves
line endings, inline spacing, semicolons and the contents of comments and
literals, including template interpolation. `-w` replaces changed regular
files atomically. `--check` lists paths needing formatting and exits nonzero
when there are changes. The default writes one formatted source to stdout.

## C++ bindings and dependencies

```sh
pomec bindings -plan selections.json -I include > bindings.json
pomec deps -project pomec.json
```

`bindings` shares the declaration selection and reviewed contract handling of
`pomeranian-bindings`. Supply the functions and contracts in a plan. The
result is the catalog consumed by `-cpp-bindings` or the project's
`cppBindings` field. See [verified imports](cpp-verified-imports.md) for
contracts requiring Kenbi.

`deps` uses the frontend's module resolution rules and returns versioned JSON
with sorted canonical source paths and built-in module names. It includes
the selected catalog path and its header names before C++ include resolution.
For transitive C++ includes, use the native compiler's dependency reporting.

## Object files and assembly

```sh
pomec build -c -kenbi "<path-to-kenbi>" -o build/main.o main.kirsrc
pomec build -c -library sample -kenbi "<path-to-kenbi>" -o build/sample.o library.kirsrc
pomec emit -emit asm -executable -kenbi "<path-to-kenbi>" -o build/main.s main.kirsrc
pomec emit -emit asm -freestanding -kenbi "<path-to-kenbi>" core.kirsrc
```

`build -c` produces a Linux x86_64 relocatable ELF object. It requires an
explicit `-o` and checks the artifact before replacing an existing object.
`-library` selects an exported library. `emit -emit asm` writes to stdout or
the requested file. Assembly includes a program entry point when
`-executable` is selected. Both operations pass generated C++ through Kenbi
before Clang runs and use the host data model. Freestanding options select
the restricted source profile and `-ffreestanding` for Clang.

Results and reproduction steps are in the
[workflow verification record](verification/workflow-and-cpp-reference.md).
