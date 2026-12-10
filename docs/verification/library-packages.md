# Library package verification

Hosted Linux x86_64 with Go 1.26.10, Clang 14.0.0, libstdc++, CMake 3.22.1
and Ninja 1.10.1. The selected Kenbi 0.3.0 release build used Nim 2.2.10 and
committed revision `e784586001b9b8266d3b896dcde129c0519e4a45`. The diff from
`e8e5a3f98de7eb65d7b5d04feb29020e67a71025` affects tests and CI.

| Binary | SHA-256 |
| --- | --- |
| Kenbi | `9bce40d53f1e33160d3fdebcf87f0be1ad717377994def90162789ad0ed6a4e5` |
| libclang 14 | `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5` |

The frontend bootstrap passed the Kenbi positive controls and the checks for
all 239 translation units before compiling the frontend. The library build
passed the positive controls and file-wide ownership, bounds and initialization
checking for its generated translation unit, with zero Red results and zero
unsafe vouches. The reported scope covered 22 function-name entries.

- The installed package was moved to another directory. An independent C++
  consumer found its header and archive through `command_api::command_api`.
  The consumer output matched the handwritten `emitted-library` reference.
- With vcpkg baseline `4918511c71e2b5c624a1fa4cc85aa744b7b71d3c`, the
  package command resolved `fmt:x64-linux@12.2.1` from a manifest. A separate
  CMake consumer resolved the exported target and transitive `fmt::fmt` target
  using the same manifest. The vcpkg triplet used the system C++ compiler and
  the Pomeranian target used Clang with libstdc++. The consumer printed `42`
  and received the package's public compile definition through the target.
- Full Valgrind 3.18.1 reported zero errors and zero live heap bytes for the
  relocated-package consumer and the vcpkg consumer. An ASan+UBSan build of
  the generated implementation and its consumer also matched the handwritten
  reference with no diagnostics. Leak detection for that run was disabled.
- Focused Go tests and `go vet` passed. The package tests check the configure,
  Kenbi, build and install order. Red and a mutated check input stop the build
  and leave no installed prefix or staging directory. A second install to an
  existing prefix was rejected.

To reproduce the package and consumer setups, see
[building a Pomeranian library package](../library-packages.md). The input
library is [the compiler-command example](../../examples/compiler-commands/library.kirsrc).
The [handwritten reference](../../examples/native-build/reference.cpp) accepts
`emitted-library` as its scenario.

## Standalone vcpkg management

On Linux x86_64, vcpkg `2026-11-30-43a535d19973ad34883828ded8ccac274e6905ed`
initialized builtin baseline `fc480a994707ac103861b3628c9fcd26b1cf8c81` through
`pomec install vcpkg:sqlite3`. It downloaded the SQLite 3.54.1 source archive
from `sqlite.org` and installed the `x64-linux` port. A standalone CMake
consumer used Clang 14.0.0, Ninja and the installed vcpkg target to run
`select 42` and print `42`.

`pomec install -source vcpkg` restored the same dependency set in a separate
directory with a byte-identical manifest. An update preview left the manifest
unchanged. The live update used the current baseline and had no newer ports
to apply. A controlled CLI test also checks a baseline change and restoration
of the previous manifest after an install failure. Uninstall removed the
SQLite declaration and the installed SQLite header from the first project.
