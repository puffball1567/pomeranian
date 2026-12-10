# Third-party notices

Pomeranian's own source is licensed under [Apache-2.0](LICENSE). Copyright
attribution appears in the [project notice](NOTICE). The
[generated-output permission](docs/generated-output-permission.md) covers
Pomeranian code automatically incorporated into user output.

## Source distribution

The [source archive](docs/source-distribution.md#archive-profile-and-reproducibility)
contains project source, verification records, the full project license and the
project notice. Tools and toolchain components in the table are obtained
separately. Links for those external tools identify their upstream terms.

## Tools and toolchain components

| Component | Use in Pomeranian | Upstream license |
| --- | --- | --- |
| Koichiro | External checker for the compiler and generated C++ | [Apache-2.0](https://github.com/puffball1567/koichiro#license) |
| Go | Builds the CLI and binding utilities | [BSD-3-Clause](https://go.dev/LICENSE) |
| LLVM / Clang | Compiles C++ and discovers declarations for native bindings | [Apache-2.0 WITH LLVM-exception](https://llvm.org/LICENSE.txt) |
| GNU libstdc++ | C++ standard library in the documented Linux toolchain | [GPLv3 with the GCC Runtime Library Exception for covered files](https://gcc.gnu.org/onlinedocs/libstdc++/manual/license.html) |
| CMake | Configures and installs native library packages | [BSD-3-Clause](https://cmake.org/licensing/) |
| Ninja | Runs native package builds | [Apache-2.0](https://github.com/ninja-build/ninja/blob/master/COPYING) |
| vcpkg | Resolves and installs native library dependencies | [MIT for the tool](https://github.com/microsoft/vcpkg-tool/blob/main/LICENSE.txt) and [MIT for the ports repository](https://github.com/microsoft/vcpkg/blob/master/LICENSE.txt) |
| Git | Fetches and snapshots source packages | [GPLv2 by default, with file-specific terms](https://github.com/git/git/blob/master/COPYING) |

## Prebuilt compiler binaries

The Go-built `pomec` and `pomeranian-bindings` binaries incorporate Go runtime
and standard-library code. Go's BSD-3-Clause terms require the copyright
notice, license conditions and disclaimer to accompany binary redistribution.
Bootstrap copies the selected Go toolchain's notices into the built bundle
under `licenses/go`.
The [complete Go license and copyright notice](docs/licenses/Go-BSD-3-Clause.txt)
is included verbatim from Go 1.26.10. Its text is identical to the license
files for `golang.org/x/crypto`, `golang.org/x/net`, `golang.org/x/sys`
and `golang.org/x/text`, which appear in the combined dependency list of the
two commands on the documented Linux profile.

When distributing prebuilt binaries, include the project license, project
notice and the full notices required by the toolchain code and dependencies
shipped with or incorporated into that build. Check the exact toolchain and
link inputs for additional license texts and required notices. Libraries
obtained through vcpkg or Git retain their own licenses.

## External test references

The C++ parity suite uses independently written Pomeranian fixtures and
handwritten C++ comparisons. Clang and libc++ tests informed the choice of
behaviors to check. The specific upstream references are listed in the
[C++ parity audit](docs/cpp-parity-audit.md#c-test-references).
